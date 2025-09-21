package template

type ReportVariableOutputDataType string

const (
	DECIMAL   ReportVariableOutputDataType = "DECIMAL"
	STRING    ReportVariableOutputDataType = "STRING"
	DATE      ReportVariableOutputDataType = "DATE"
	TIMESTAMP ReportVariableOutputDataType = "TIMESTAMP"
	BOOLEAN   ReportVariableOutputDataType = "BOOLEAN"
)
