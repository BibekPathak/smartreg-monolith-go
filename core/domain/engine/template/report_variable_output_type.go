package template

type ReportVariableOutputType string

const (
	VARIABLE                         ReportVariableOutputType = "VARIABLE"
	VARIABLE_BASELINE                ReportVariableOutputType = "VARIABLE_BASELINE"
	VARIABLE_QTR_BASELIN             ReportVariableOutputType = "VARIABLE_QTR_BASELIN"
	VARIABLE_YR_BASELIN              ReportVariableOutputType = "VARIABLE_YR_BASELIN"
	TEMPLATE_EXPRESSION              ReportVariableOutputType = "TEMPLATE_EXPRESSION"
	TEMPLATE_EXPRESSION_BASELINE     ReportVariableOutputType = "TEMPLATE_EXPRESSION_BASELINE"
	TEMPLATE_EXPRESSION_QTR_BASELINE ReportVariableOutputType = "TEMPLATE_EXPRESSION_QTR_BASELINE"
	TEMPLATE_EXPRESSION_YR_BASELINE  ReportVariableOutputType = "TEMPLATE_EXPRESSION_YR_BASELINE"
)
