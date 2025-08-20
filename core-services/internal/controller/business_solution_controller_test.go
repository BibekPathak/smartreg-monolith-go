package controller

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/smarbltech/smartreg-monolith-go/core-services/internal/services"
)

type TestDbSetup struct {
	Conn                       *pgx.Conn
	GinEngine                  *gin.Engine
	ApiRouter                  *gin.RouterGroup
	BusinessSolutionController *BusinessSolutionController
}

var testDbSetup *TestDbSetup

func TestMain(m *testing.M) {
	conn, err := pgx.Connect(context.Background(), "postgres://smartreg:smartreg@localhost:55432/smartregdb")
	if err != nil {
		fmt.Printf("Unable to connect to database: %v\n", err)
		os.Exit(1) // Exit with non-zero code if connection fails
	}

	bussSolnService := services.NewBusinessSolutionService(conn)

	gin.SetMode(gin.TestMode)
	ginEngine := gin.Default()

	bussSolnController := NewBusinessSolutionController(&BusinessSolutionControllerDeps{
		ApiRouter: ginEngine.Group("/api/v1/"),
		Service:   bussSolnService})

	testDbSetup = &TestDbSetup{Conn: conn, GinEngine: ginEngine, BusinessSolutionController: bussSolnController}

	code := m.Run()

	defer conn.Close(context.Background())

	os.Exit(code) // Exit with the test run's exit code
}

func TestGetBusinessSolutions(t *testing.T) {

	// Create a test request
	req, err := http.NewRequest(http.MethodGet, "/api/v1/solution/", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	// Create a ResponseRecorder to record the response
	w := httptest.NewRecorder()

	// Perform the request
	testDbSetup.GinEngine.ServeHTTP(w, req)

	// Assert the response status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	fmt.Printf("Response: %s\n", w.Body.String())
}
