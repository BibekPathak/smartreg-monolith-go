package business_solution_test

import (
	"encoding/json"
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/core/api/models/business_solution"
)

func TestBussSoln_JSONSerialization(t *testing.T) {
	solutionCd := "SOL001"
	solutionName := "Test Solution"
	solutionDesc := "A test business solution"
	solutionImage := "image.png"
	isActive := true
	displaySeq := 1
	readOnlyView := "readonly"

	bussSoln := &business_solution.BussSoln{
		SolutionCd:    &solutionCd,
		SolutionName:  &solutionName,
		SolutionDesc:  &solutionDesc,
		SolutionImage: &solutionImage,
		IsActive:      &isActive,
		DisplaySeq:    &displaySeq,
		ReadOnlyView:  &readOnlyView,
	}

	data, err := json.Marshal(bussSoln)
	if err != nil {
		t.Fatalf("Failed to marshal BussSoln: %v", err)
	}

	// Check that some expected fields are present in the JSON
	jsonStr := string(data)

	var deserialized business_solution.BussSoln
	if err := json.Unmarshal([]byte(jsonStr), &deserialized); err != nil {
		t.Fatalf("Failed to unmarshal jsonStr into BussSoln: %v", err)
	}

	if deserialized.SolutionCd == nil || *deserialized.SolutionCd != solutionCd {
		t.Errorf("Expected SolutionCd to be %s, got %v", solutionCd, deserialized.SolutionCd)
	}
	if deserialized.SolutionName == nil || *deserialized.SolutionName != solutionName {
		t.Errorf("Expected SolutionName to be %s, got %v", solutionName, deserialized.SolutionName)
	}
}
