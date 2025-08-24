package template

import (
	"fmt"
	"strings"
)

type TemplateExpression struct {
	Id                 string
	DataObject         string
	DataObjectColumn   string
	TemplateDataType   TemplateDataType
	SubTotalRequired   bool
	SubTotalAfterRows  int
	LookBackPeriod     *int
	LookupData         bool
	TemplateFilterList []*TemplateFilter
	PickFirstValue     bool
	ReportName         string
	VariableName       string
	DefaultValue       *TemplateDefaultValue
}

func (t *TemplateExpression) String() string {
	prefix := "$$"

	var filters string
	if len(t.TemplateFilterList) > 0 {
		filterStrs := make([]string, 0, len(t.TemplateFilterList))
		for _, f := range t.TemplateFilterList {
			if f != nil {
				filterStrs = append(filterStrs, f.String())
			}
		}
		if len(filterStrs) > 0 {
			filters = fmt.Sprintf(" {\n\t%s\n}", strings.Join(filterStrs, ",\n\t"))
		}
	}

	if t.ReportName != "" {
		return fmt.Sprintf("[TemplateExpression: %s[DataObject: %s].[DataObjectColumn: %s]%s ]",
			prefix, t.DataObject, t.DataObjectColumn, filters)
	}

	return fmt.Sprintf("[TemplateExpression: %s[DataObject: %s].[DataObjectColumn: %s]%s]",
		prefix, t.DataObject, t.DataObjectColumn, filters)
}
