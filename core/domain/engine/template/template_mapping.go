package template

import (
	attributedatatype "github.com/smarbltech/smartreg-monolith-go/core/domain/models/types/attribute_data_type"
	"github.com/smarbltech/smartreg-monolith-go/parsers/template"
)

type FormulaReportTemplateMapping struct {
	RowNum        string               `json:"rowNum"`
	ColumnNum     string               `json:"columnNum"`
	FormulaString string               `json:"formulaString"`
	MappingParts  []FormulaMappingPart `json:"mappingParts"`
	CellStyle     string               `json:"cellStyle"`
}

type FormulaMappingPart struct {
	MappingPartType                FormulaMappingPartType          `json:"mappingPartType"`
	LookupReportTemplateMapping    *LookupReportTemplateMapping    `json:"lookupReportTemplateMapping,omitempty"`
	PickFirstReportTemplateMapping *PickFirstReportTemplateMapping `json:"pickFirstReportTemplateMapping,omitempty"`
	ReportVariableMapping          *ReportVariableMapping          `json:"reportVariableMapping,omitempty"`
}

type FormulaMappingPartType string

const (
	FMPT_LOOKUP     FormulaMappingPartType = "LOOKUP"
	FMPT_VARIABLE   FormulaMappingPartType = "VARIABLE"
	FMPT_PICK_FIRST FormulaMappingPartType = "PICK_FIRST"
)

type LookupReportTemplateMapping struct {
	DataObjectID           *int                                 `json:"dataObjectId,omitempty"`
	TemplateDataType       *template.TemplateDataType           `json:"templateDataType,omitempty"`
	LookBackPeriod         *int                                 `json:"lookBackPeriod,omitempty"`
	OutputColumnName       string                               `json:"outputColumnName,omitempty"`
	FilterValues           []*template.TemplateFilter           `json:"filterValues,omitempty"`
	RowNum                 string                               `json:"rowNum,omitempty"`
	ColumnNum              string                               `json:"columnNum,omitempty"`
	Value                  any                                  `json:"value,omitempty"`
	ExpectedOutputDataType *attributedatatype.AttributeDataType `json:"expectedOutputDataType,omitempty"`
	TemplateExpressionID   string                               `json:"templateExpressionId,omitempty"`
	DefaultValue           *template.TemplateDefaultValue       `json:"defaultValue,omitempty"`
	CellStyle              string                               `json:"cellStyle,omitempty"`
}

type PickFirstReportTemplateMapping struct {
	DataObjectID           *int                                 `json:"dataObjectId,omitempty"`
	TemplateDataType       *template.TemplateDataType           `json:"templateDataType,omitempty"`
	ColumnName             string                               `json:"columnName,omitempty"`
	RowNum                 string                               `json:"rowNum,omitempty"`
	ColumnNum              string                               `json:"columnNum,omitempty"`
	Value                  any                                  `json:"value,omitempty"`
	ExpectedOutputDataType *attributedatatype.AttributeDataType `json:"expectedOutputDataType,omitempty"`
	TemplateExpressionID   string                               `json:"templateExpressionId,omitempty"`
	DefaultValue           *template.TemplateDefaultValue       `json:"defaultValue,omitempty"`
	CellStyle              string                               `json:"cellStyle,omitempty"`
}

type ReportVariableMapping struct {
	VariableName           string                               `json:"variableName,omitempty"`
	TemplateDataType       *template.TemplateDataType           `json:"templateDataType,omitempty"`
	RowNum                 string                               `json:"rowNum,omitempty"`
	ColumnNum              string                               `json:"columnNum,omitempty"`
	Value                  any                                  `json:"value,omitempty"`
	ExpectedOutputDataType *attributedatatype.AttributeDataType `json:"expectedOutputDataType,omitempty"`
	DefaultValue           *template.TemplateDefaultValue       `json:"defaultValue,omitempty"`
	CellStyle              string                               `json:"cellStyle,omitempty"`
	ReportName             string                               `json:"reportName,omitempty"`
}
