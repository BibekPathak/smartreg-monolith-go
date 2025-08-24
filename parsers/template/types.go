package template

import "fmt"

type TemplateDataType string

const (
	VARIABLE                  TemplateDataType = "VARIABLE"
	VARIABLE_BASELINE         TemplateDataType = "VARIABLE_BASELINE"
	VARIABLE_BASELINE_QUARTER TemplateDataType = "VARIABLE_BASELINE_QUARTER"
	VARIABLE_BASELINE_YEAR    TemplateDataType = "VARIABLE_BASELINE_YEAR"
	CURRENT                   TemplateDataType = "CURRENT"
	BASELINE                  TemplateDataType = "BASELINE"
	BASELINE_QUARTER          TemplateDataType = "BASELINE_QUARTER"
	BASELINE_YEAR             TemplateDataType = "BASELINE_YEAR"
	BOTH                      TemplateDataType = "BOTH"
	BOTH_QUARTER              TemplateDataType = "BOTH_QUARTER"
	BOTH_YEAR                 TemplateDataType = "BOTH_YEAR"
)

func (t TemplateDataType) String() string {
	return fmt.Sprintf("[TemplateDataType: %s]", string(t))
}

type FilterOperation string

const (
	EQUAL     FilterOperation = "EQUAL"
	NOT_EQUAL FilterOperation = "NOT_EQUAL"
	IN        FilterOperation = "IN"
	NOT_IN    FilterOperation = "NOT_IN"
)

func (f FilterOperation) String() string {
	return fmt.Sprintf("[FilterOperation: %s]", string(f))
}

type TemplateDefaultValueDataType string

const (
	STRING  TemplateDefaultValueDataType = "STRING"
	INTEGER TemplateDefaultValueDataType = "INTEGER"
	DECIMAL TemplateDefaultValueDataType = "DECIMAL"
)

func (t TemplateDefaultValueDataType) String() string {
	return fmt.Sprintf("[TemplateDefaultValueDataType: %s]", string(t))
}
