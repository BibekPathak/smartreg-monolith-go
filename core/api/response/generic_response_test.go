package response_test

import (
	"reflect"
	"testing"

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
