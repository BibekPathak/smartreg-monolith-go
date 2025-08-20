package services

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/smarbltech/smartreg-monolith-go/core/api/models/business_solution"
)

type TestDbSetup struct {
	Conn *pgx.Conn
}

var testDbSetup *TestDbSetup

func TestMain(m *testing.M) {
	conn, err := pgx.Connect(context.Background(), "postgres://smartreg:smartreg@localhost:55432/smartregdb")
	if err != nil {
		fmt.Printf("Unable to connect to database: %v\n", err)
		os.Exit(1) // Exit with non-zero code if connection fails
	}

	testDbSetup = &TestDbSetup{Conn: conn}

	code := m.Run()

	defer conn.Close(context.Background())

	os.Exit(code) // Exit with the test run's exit code
}

func printSolution(solutions []business_solution.BussSoln) {
	fmt.Printf("Paginated Business Solutions: %d found\n", len(solutions))
	for _, solution := range solutions {
		fmt.Printf("Business Solution: %v - %v\n", *solution.SolutionCd, *solution.SolutionName)
	}
}

func TestGetBusinessSolutions(t *testing.T) {
	service := NewBusinessSolutionService(testDbSetup.Conn)

	solutions, err := service.GetAllBusinessSolutions()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(solutions) == 0 {
		t.Error("Expected to get some business solutions, got none")
	}
	printSolution(solutions)
}

func TestGetPaginatedBusinessSolutions(t *testing.T) {
	service := NewBusinessSolutionService(testDbSetup.Conn)

	solutions, err := service.GetBusinessSolutions(0, 2)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(solutions) == 0 {
		t.Error("Expected to get some business solutions, got none")
	}
	printSolution(solutions)

	solutions1, err1 := service.GetBusinessSolutions(3, 2)
	if err1 != nil {
		t.Fatalf("Expected no error, got %v", err1)
	}

	if len(solutions1) == 0 {
		t.Error("Expected to get some business solutions, got none")
	}
	printSolution(solutions1)
}
