package response_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/core/api/models/business_solution"
	"github.com/smarbltech/smartreg-monolith-go/core/api/response"
)

func TestGenericResponse(t *testing.T) {
	// Test with string data
	data := "test data"
	res := response.GenericResponse[string]{
		Data:       &data,
		Total:      10,
		TotalPages: 2,
		PageNum:    1,
		Status:     "success",
		Message:    "Operation completed successfully",
	}

	if !reflect.DeepEqual(res.Data, &data) {
		t.Errorf("Expected Data to be %v, got %v", &data, res.Data)
	}
	if res.Total != 10 {
		t.Errorf("Expected Total to be 10, got %d", res.Total)
	}
	if res.TotalPages != 2 {
		t.Errorf("Expected TotalPages to be 2, got %d", res.TotalPages)
	}
	if res.PageNum != 1 {
		t.Errorf("Expected PageNum to be 1, got %d", res.PageNum)
	}
	if res.Status != "success" {
		t.Errorf("Expected Status to be 'success', got %s", res.Status)
	}
	if res.Message != "Operation completed successfully" {
		t.Errorf("Expected Message to be 'Operation completed successfully', got %s", res.Message)
	}

	// Test with struct data
	type testData struct {
		ID   int
		Name string
	}
	structData := testData{ID: 1, Name: "Test"}
	structResponse := response.GenericResponse[testData]{
		Data:    &structData,
		Status:  "success",
		Message: "Struct data retrieved",
	}

	if !reflect.DeepEqual(structResponse.Data, &structData) {
		t.Errorf("Expected Data to be %v, got %v", &structData, structResponse.Data)
	}
	if structResponse.Status != "success" {
		t.Errorf("Expected Status to be 'success', got %s", structResponse.Status)
	}
	if structResponse.Message != "Struct data retrieved" {
		t.Errorf("Expected Message to be 'Struct data retrieved', got %s", structResponse.Message)
	}
}

func TestGenericResponse_JSONSerializationWithBussSoln(t *testing.T) {
	solutionCd := "SOL002"
	solutionName := "Another Solution"
	solutionDesc := "Another test business solution"
	solutionImage := "image2.png"
	isActive := false
	displaySeq := 2
	readOnlyView := "readonly2"

	bussSoln := &business_solution.BussSoln{
		SolutionCd:    &solutionCd,
		SolutionName:  &solutionName,
		SolutionDesc:  &solutionDesc,
		SolutionImage: &solutionImage,
		IsActive:      &isActive,
		DisplaySeq:    &displaySeq,
		ReadOnlyView:  &readOnlyView,
	}

	resp := &response.GenericResponse[business_solution.BussSoln]{
		Status:     "success",
		Message:    "Fetched successfully",
		Data:       bussSoln,
		TotalPages: 1,
		PageNum:    1,
		Total:      1,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Failed to marshal GenericResponse: %v", err)
	}

	fmt.Printf("Serialized JSON: %v\n", string(data))

	var deserialized response.GenericResponse[business_solution.BussSoln]

	if err := json.Unmarshal(data, &deserialized); err != nil {
		t.Fatalf("Failed to unmarshal GenericResponse: %v", err)
	}

	if deserialized.Status != "success" {
		t.Errorf("Expected Status to be 'success', got %s", deserialized.Status)
	}
	if deserialized.Message != "Fetched successfully" {
		t.Errorf("Expected Message to be 'Fetched successfully', got %s", deserialized.Message)
	}

	if deserialized.Data.SolutionCd == nil || *deserialized.Data.SolutionCd != solutionCd {
		t.Errorf("Expected SolutionCd to be %s, got %v", solutionCd, deserialized.Data.SolutionCd)
	}
	if deserialized.Data.SolutionName == nil || *deserialized.Data.SolutionName != solutionName {
		t.Errorf("Expected SolutionName to be %s, got %v", solutionName, deserialized.Data.SolutionName)
	}
}

func TestGenericResponseList_JSONSerializationWithBussSolnList(t *testing.T) {
	solutionCd1 := "SOL001"
	solutionName1 := "Test Solution 1"
	solutionDesc1 := "Test business solution 1"
	solutionImage1 := "image1.png"
	isActive1 := true
	displaySeq1 := 1
	readOnlyView1 := "readonly1"

	solutionCd2 := "SOL002"
	solutionName2 := "Test Solution 2"
	solutionDesc2 := "Test business solution 2"
	solutionImage2 := "image2.png"
	isActive2 := false
	displaySeq2 := 2
	readOnlyView2 := "readonly2"

	bussSolnList := []business_solution.BussSoln{
		{
			SolutionCd:    &solutionCd1,
			SolutionName:  &solutionName1,
			SolutionDesc:  &solutionDesc1,
			SolutionImage: &solutionImage1,
			IsActive:      &isActive1,
			DisplaySeq:    &displaySeq1,
			ReadOnlyView:  &readOnlyView1,
		},
		{
			SolutionCd:    &solutionCd2,
			SolutionName:  &solutionName2,
			SolutionDesc:  &solutionDesc2,
			SolutionImage: &solutionImage2,
			IsActive:      &isActive2,
			DisplaySeq:    &displaySeq2,
			ReadOnlyView:  &readOnlyView2,
		},
	}

	responseList := response.GenericResponsePage[business_solution.BussSoln]{
		Status:     "success",
		Message:    "Fetched successfully",
		Data:       bussSolnList,
		TotalPages: 1,
		PageNum:    1,
		Total:      int64(len(bussSolnList)),
	}

	data, err := json.Marshal(responseList)
	if err != nil {
		t.Fatalf("Failed to marshal GenericResponsePage: %v", err)
	}

	fmt.Printf("Serialized JSON List: %v\n", string(data))

	var deserializedList response.GenericResponsePage[business_solution.BussSoln]

	if err := json.Unmarshal(data, &deserializedList); err != nil {
		t.Fatalf("Failed to unmarshal GenericResponsePage: %v", err)
	}

	if deserializedList.Status != "success" {
		t.Errorf("Expected Status to be 'success', got %s", deserializedList.Status)
	}
	if deserializedList.Message != "Fetched successfully" {
		t.Errorf("Expected Message to be 'Fetched successfully', got %s", deserializedList.Message)
	}
	if len(deserializedList.Data) != 2 {
		t.Errorf("Expected 2 business solutions, got %d", len(deserializedList.Data))
	}
}
