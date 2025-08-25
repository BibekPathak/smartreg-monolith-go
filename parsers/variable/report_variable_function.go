package variable

type ReportVariableFunction interface {
	FunctionName() string
	Apply(args []ReportVariableResult) ReportVariableResult
}
