package variable_test

import (
	"math/big"
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/parsers/variable"
)

func TestExpressionEval_Basic(t *testing.T) {
	exp := `$$do1.field1 { lookupData field1='test'} + 5`

	rve, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}

	varMap := make(map[string]any)
	baseLineVarMap := make(map[string]any)
	baseLineQuarterVarMap := make(map[string]any)
	baseLineYearVarMap := make(map[string]any)
	functionMap := make(map[string]variable.ReportVariableFunction)

	templates := rve.GetAllTemplateExpression()
	varMap[templates[0].Id] = *big.NewFloat(10)

	res, err := rve.Evaluate(varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
	if err != nil {
		t.Fatalf("error evaluating valid expression: %s", err)
	}

	if val, ok := res.Value.(big.Float); ok {
		if val.Cmp(big.NewFloat(15)) != 0 {
			t.Fatalf("expected - %d got - %s", 15, val.String())
		}
	}

}

func TestExpressionEval_BasicWithVar(t *testing.T) {
	exp := `$$do1.field1 { lookupData field1='test'} + 5*@@var1`

	rve, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}

	varMap := make(map[string]any)
	baseLineVarMap := make(map[string]any)
	baseLineQuarterVarMap := make(map[string]any)
	baseLineYearVarMap := make(map[string]any)
	functionMap := make(map[string]variable.ReportVariableFunction)

	templates := rve.GetAllTemplateExpression()
	varMap[templates[0].Id] = *big.NewFloat(10)
	varMap["var1"] = 4

	res, err := rve.Evaluate(varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
	if err != nil {
		t.Fatalf("error evaluating valid expression: %s", err)
	}

	expected := float64(30)
	if val, ok := res.Value.(big.Float); ok {
		if val.Cmp(big.NewFloat(expected)) != 0 {
			t.Fatalf("expected - %f got - %s", expected, val.String())
		}
	}

}

func TestExpressionEval_BasicWithReport(t *testing.T) {
	exp := `$$do1.field1 { lookupData field1='test'} + 5 * @@report1.var1`

	rve, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}

	varMap := make(map[string]any)
	baseLineVarMap := make(map[string]any)
	baseLineQuarterVarMap := make(map[string]any)
	baseLineYearVarMap := make(map[string]any)
	functionMap := make(map[string]variable.ReportVariableFunction)

	templates := rve.GetAllTemplateExpression()
	varMap[templates[0].Id] = *big.NewFloat(10)
	varMap["report1.var1"] = 4

	res, err := rve.Evaluate(varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
	if err != nil {
		t.Fatalf("error evaluating valid expression: %s", err)
	}

	expected := float64(30)
	if val, ok := res.Value.(big.Float); ok {
		if val.Cmp(big.NewFloat(expected)) != 0 {
			t.Fatalf("expected - %f got - %s", expected, val.String())
		}
	}
}

func TestExpressionEval_BasicWithBracket(t *testing.T) {
	exp := `($$do1.field1 { lookupData field1='test'} + 5) * @@var1`

	rve, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}

	varMap := make(map[string]any)
	baseLineVarMap := make(map[string]any)
	baseLineQuarterVarMap := make(map[string]any)
	baseLineYearVarMap := make(map[string]any)
	functionMap := make(map[string]variable.ReportVariableFunction)

	templates := rve.GetAllTemplateExpression()
	varMap[templates[0].Id] = *big.NewFloat(10)
	varMap["var1"] = 4

	res, err := rve.Evaluate(varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
	if err != nil {
		t.Fatalf("error evaluating valid expression: %s", err)
	}

	expected := float64(60)
	if val, ok := res.Value.(big.Float); ok {
		if val.Cmp(big.NewFloat(expected)) != 0 {
			t.Fatalf("expected - %f got - %s", expected, val.String())
		}
	}
}

func TestExpressionEval_BasicWithConcat(t *testing.T) {
	exp := `$$do1.field1 { lookupData field1='test'} || ' ' || @@var1`

	rve, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}

	varMap := make(map[string]any)
	baseLineVarMap := make(map[string]any)
	baseLineQuarterVarMap := make(map[string]any)
	baseLineYearVarMap := make(map[string]any)
	functionMap := make(map[string]variable.ReportVariableFunction)

	templates := rve.GetAllTemplateExpression()
	varMap[templates[0].Id] = "val 1"
	varMap["var1"] = "4"

	res, err := rve.Evaluate(varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
	if err != nil {
		t.Fatalf("error evaluating valid expression: %s", err)
	}

	expected := "val 14"
	if val, ok := res.Value.(string); ok {
		if val != expected {
			t.Fatalf("expected - %s got - %s", expected, val)
		}
	}
}

func TestExpressionEval_ConditionalEvaluation(t *testing.T) {
	exp := `if($$do1.field1 { lookupData field1='test'} > 10)  {@@var1 } else { 5 }`

	rve, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}

	varMap := make(map[string]any)
	baseLineVarMap := make(map[string]any)
	baseLineQuarterVarMap := make(map[string]any)
	baseLineYearVarMap := make(map[string]any)
	functionMap := make(map[string]variable.ReportVariableFunction)

	templates := rve.GetAllTemplateExpression()
	varMap[templates[0].Id] = 10
	varMap["var1"] = 4

	res, err := rve.Evaluate(varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
	if err != nil {
		t.Fatalf("error evaluating valid expression: %s", err)
	}

	expected := 5
	if val, ok := res.Value.(big.Float); ok {
		if val.Cmp(big.NewFloat(float64(expected))) != 0 {
			t.Fatalf("expected - %d got - %s", expected, val.String())
		}
	}
}

func TestExpressionEval_BaselineVariables(t *testing.T) {
	exp := `@@var1 + #@var1 + Q@var1 + Y@var1`

	rve, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}

	varMap := make(map[string]any)
	baseLineVarMap := make(map[string]any)
	baseLineQuarterVarMap := make(map[string]any)
	baseLineYearVarMap := make(map[string]any)
	functionMap := make(map[string]variable.ReportVariableFunction)

	varMap["var1"] = 10
	baseLineVarMap["var1"] = 20
	baseLineQuarterVarMap["var1"] = 30
	baseLineYearVarMap["var1"] = 40

	res, err := rve.Evaluate(varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
	if err != nil {
		t.Fatalf("error evaluating valid expression: %s", err)
	}

	expected := 100
	if val, ok := res.Value.(big.Float); ok {
		if val.Cmp(big.NewFloat(float64(expected))) != 0 {
			t.Fatalf("expected - %d got - %s", expected, val.String())
		}
	}
}

func TestExpressionEval_UserInput(t *testing.T) {
	exp := `@@var1 + #@var1 + Q@var1 + Y@var1 + ?userInput1?`

	rve, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}

	varMap := make(map[string]any)
	baseLineVarMap := make(map[string]any)
	baseLineQuarterVarMap := make(map[string]any)
	baseLineYearVarMap := make(map[string]any)
	functionMap := make(map[string]variable.ReportVariableFunction)

	varMap["var1"] = 10
	baseLineVarMap["var1"] = 20
	baseLineQuarterVarMap["var1"] = 30
	baseLineYearVarMap["var1"] = 40
	varMap["userInput1"] = 50

	res, err := rve.Evaluate(varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
	if err != nil {
		t.Fatalf("error evaluating valid expression: %s", err)
	}

	expected := 150
	if val, ok := res.Value.(big.Float); ok {
		if val.Cmp(big.NewFloat(float64(expected))) != 0 {
			t.Fatalf("expected - %d got - %s", expected, val.String())
		}
	}
}
