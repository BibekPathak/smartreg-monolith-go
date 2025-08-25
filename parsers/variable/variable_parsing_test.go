package variable_test

import (
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/parsers/variable"
)

func TestMain(m *testing.M) {
	m.Run()
}

func TestExpressionParsing_TemplateExpression(t *testing.T) {
	exp := `$$do1.field1 { lookupData field1='test'} + 5`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_TemplateExpressionPickFirst(t *testing.T) {
	exp := `$$obj1.col1 { lookupData field1='test'} + $$obj2.col2 { lookupData field1='test'}`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_VariableNameExpression(t *testing.T) {
	exp := `#@varName * Q@anotherVar * Y@thirdVar + @@FourthVar`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_ReportNameExpression(t *testing.T) {
	exp := `#@report1.varName * Q@report2.anotherVar * Y@report3.thirdVar`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_LiteralExpression(t *testing.T) {
	exp := `5.25 / 2.0`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_UnaryExpression(t *testing.T) {
	exp := `-@@varName`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_BracketExpression(t *testing.T) {
	exp := `(@@varName + 5) * 3`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_ArithmeticExpression(t *testing.T) {
	exp := `@@var1 * (@@var2 + 10) - @@var3 / 2`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_ConditionalExpression(t *testing.T) {
	exp := `if (@@var1 > @@var2 and @@var3 <= 100) { @@var1 }`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_ConditionalExpressionWithElse(t *testing.T) {
	exp := `if (@@var1 > @@var2 and @@var3 <= 100) { @@var1 } else { @@var4 }`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_ConditionalExpressionWithElseIf(t *testing.T) {
	exp := `if (@@var1 > @@var2 and @@var3 <= 100) { @@var1 } else if (@@var5 == @@var6) { @@var4 } else { @@var7 }`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_FunctionCallExpression(t *testing.T) {
	exp := `myFunction(@@arg1, @@arg2)`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}

func TestExpressionParsing_FunctionCallExpressionWithNestedExpressions(t *testing.T) {
	exp := `myFunction(@@arg1 + 5, @@arg2 * 10)`

	_, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}
}
