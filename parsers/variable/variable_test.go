package variable_test

import (
	"fmt"
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/parsers/variable"
)

func TestMain(m *testing.M) {
	m.Run()
}

func TestValueExpression_Successful(t *testing.T) {
	exp := `$$BRF001_Final_Output.Amount {lookupData B10A_Child_Line_Item='Debt securities' ,B10A_Parent_Line_Item='Available for sale' ,LCY_FCY_Flag='LCY' ,Residence_Flag='R'}`
	// exp := `123`

	rve, err := variable.ParseVariableExpression(exp)
	if err != nil {
		t.Fatalf("error parsing valid expression: %s", err)
	}

	fmt.Printf("Parsed Successfully: \n%+v", rve.RootNode)
}
