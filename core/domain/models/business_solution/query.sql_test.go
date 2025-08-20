package business_solution

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

type TestDbSetup struct {
	Conn *pgx.Conn
	Qtx  *Queries
}

var testDbSetup *TestDbSetup

func TestMain(m *testing.M) {
	conn, err := pgx.Connect(context.Background(), "postgres://smartreg:smartreg@localhost:55432/smartregdb")
	if err != nil {
		fmt.Printf("Unable to connect to database: %v\n", err)
		os.Exit(1) // Exit with non-zero code if connection fails
	}

	qtx := New(conn)

	testDbSetup = &TestDbSetup{Conn: conn, Qtx: qtx}

	code := m.Run()

	defer conn.Close(context.Background())

	os.Exit(code) // Exit with the test run's exit code
}

func TestGetBusinessSolution_Successs(t *testing.T) {
	// Call the function to test
	solution, err := testDbSetup.Qtx.GetBusinessSolution(context.Background(), "SREG")
	if err != nil {
		t.Errorf("GetBusinessSolution failed: %v", err)
	}

	// Check if the solution is not empty (zero value)
	if solution == (BussSolution{}) {
		t.Error("Expected a business solution, got zero value")
	}

	fmt.Printf("Business Solution: %+v\n", solution.SolutionName)
}

func TestGetBussinessSolution_NotPresent(t *testing.T) {
	// Call the function to test with a non-existent solution code
	_, err := testDbSetup.Qtx.GetBusinessSolution(context.Background(), "NONEXISTENT")

	switch err {
	case pgx.ErrNoRows:
		// Expected error for non-existent solution
		fmt.Println("No business solution found for the given code, as expected.")
	case nil:
		t.Errorf("GetBusinessSolution failed: %v", err)
	}
}
