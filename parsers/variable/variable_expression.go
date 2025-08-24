package variable

import "fmt"

type VariableExpression struct {
	Id           string
	DataType     VariableDataType
	ReportName   string
	VariableName string
}

func (v *VariableExpression) String() string {
	if v.ReportName != "" {
		return fmt.Sprintf("[VariableExpression: @@%s.%s]", v.ReportName, v.VariableName)
	}
	return fmt.Sprintf("[VariableExpression: @@%s]", v.VariableName)
}
