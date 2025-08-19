package resources_test

import (
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/core/resources"
)

func TestMain(m *testing.M) {
	m.Run()
}

func TestGetResource(t *testing.T) {
	b, err := resources.GetResource("smartreg.yml")
	if err != nil {
		t.Error(err)
	}

	if len(b) == 0 {
		t.Error("expected non-empty file bytes")
	}
}
