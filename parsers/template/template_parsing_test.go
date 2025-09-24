package template_test

import (
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	"github.com/smarbltech/smartreg-monolith-go/parsers/template"
)

func TestMain(m *testing.M) {
	logger.Init("dev")
	m.Run()
}

func TestTemplateParsing_Variable(t *testing.T) {
	expr := "@@BRF2_3_R0020_C0040"

	te, err := template.ParseTemplateExpression(expr)
	if err != nil {
		t.Fatalf("could not parse expression: %s", err)
	}

	if te.VariableName != "BRF2_3_R0020_C0040" {
		t.Fatalf("expected variable name to be %s, got %s", "BRF2_3_R0020_C0040", te.VariableName)
	}
}
