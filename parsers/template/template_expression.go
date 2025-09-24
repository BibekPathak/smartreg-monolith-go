package template

import (
	"fmt"
	"strings"

	"github.com/antlr4-go/antlr/v4"
	"github.com/smarbltech/smartreg-monolith-go/parsers"
	"github.com/smarbltech/smartreg-monolith-go/parsers/antlr/generated/template"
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

func (t *TemplateExpression) AddTemplateExpression(tf *TemplateFilter) {
	if t.TemplateFilterList == nil {
		t.TemplateFilterList = make([]*TemplateFilter, 0)
	}
	t.TemplateFilterList = append(t.TemplateFilterList, tf)
}

func ParseTemplateExpression(expr string) (*TemplateExpression, error) {
	parseErrorListener := parsers.NewParseErrorListener()

	input := antlr.NewInputStream(expr)
	lexer := template.NewTemplateLexer(input)
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(parseErrorListener)

	tokens := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := template.NewTemplateParser(tokens)
	parser.RemoveErrorListeners()
	parser.AddErrorListener(parseErrorListener)

	expListener := NewTemplateExpressionListener()
	parser.AddParseListener(expListener)
	parser.TemplateExpression().EnterRule(expListener)
	if parseErrorListener.HasError() {
		return nil, fmt.Errorf("error parsing report variable expression: %s", parseErrorListener.String())
	}

	te := expListener.TemplateExpression
	return te, nil
}
