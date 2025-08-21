package api_test

import (
	"reflect"
	"testing"

	api "github.com/smarbltech/smartreg-monolith-go/core/api"
)

func TestPage(t *testing.T) {
	// Test with slice of integers
	content := []int{1, 2, 3, 4, 5}
	page := api.Page[int]{
		Content: content,
		Size:    5,
		Total:   25,
		Number:  1,
	}

	if !reflect.DeepEqual(page.Content, content) {
		t.Errorf("Expected Content to be %v, got %v", content, page.Content)
	}
	if page.Size != 5 {
		t.Errorf("Expected Size to be 5, got %d", page.Size)
	}
	if page.Total != 25 {
		t.Errorf("Expected Total to be 25, got %d", page.Total)
	}
	if page.Number != 1 {
		t.Errorf("Expected Number to be 1, got %d", page.Number)
	}

	// Test with struct data
	type testData struct {
		ID   int
		Name string
	}
	structContent := testData{ID: 1, Name: "Test"}
	structPage := api.Page[testData]{
		Content: []testData{structContent},
		Size:    1,
		Total:   1,
		Number:  1,
	}

	if !reflect.DeepEqual(structPage.Content, []testData{structContent}) {
		t.Errorf("Expected Content to be %v, got %v", []testData{structContent}, structPage.Content)
	}
	if structPage.Size != 1 {
		t.Errorf("Expected Size to be 1, got %d", structPage.Size)
	}
	if structPage.Total != 1 {
		t.Errorf("Expected Total to be 1, got %d", structPage.Total)
	}
	if structPage.Number != 1 {
		t.Errorf("Expected Number to be 1, got %d", structPage.Number)
	}
}

func TestPageable(t *testing.T) {
	pageable := api.Pageable{
		Page: 10,
		Size: 5,
	}

	if pageable.Page != 10 {
		t.Errorf("Expected Page to be 10, got %d", pageable.Page)
	}
	if pageable.Size != 5 {
		t.Errorf("Expected Size to be 5, got %d", pageable.Size)
	}
}
