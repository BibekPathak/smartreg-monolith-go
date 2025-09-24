package template

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	template "github.com/smarbltech/smartreg-monolith-go/parsers/antlr/generated/template"
)

type TemplateExpressionListener struct {
	template.BaseTemplateParserListener
	TemplateExpression *TemplateExpression
	TemplateFilter     *TemplateFilter
}

func NewTemplateExpressionListener() *TemplateExpressionListener {
	return &TemplateExpressionListener{
		TemplateExpression: &TemplateExpression{
			Id: uuid.NewString(),
		},
	}
}

func (l *TemplateExpressionListener) ExitTemplateExpression(ctx *template.TemplateExpressionContext) {
	if ctx.VariableNameExpression() != nil {
		vctx := ctx.VariableNameExpression()

		if vctx.HASH_AT() != nil {
			l.TemplateExpression.TemplateDataType = VARIABLE_BASELINE
		} else if vctx.QUARTER_AT() != nil {
			l.TemplateExpression.TemplateDataType = VARIABLE_BASELINE_QUARTER
		} else if vctx.YEAR_AT() != nil {
			l.TemplateExpression.TemplateDataType = VARIABLE_BASELINE_YEAR
		} else {
			l.TemplateExpression.TemplateDataType = VARIABLE
		}

		if vctx.GetReportName() != nil {
			l.TemplateExpression.ReportName = vctx.GetReportName().GetText()
		}
		l.TemplateExpression.VariableName = vctx.GetVarName().GetText()
	} else if ctx.DOLLAR_HASH() != nil {
		l.TemplateExpression.TemplateDataType = BOTH
		// set default look back period to 1
		ONE := 1
		l.TemplateExpression.LookBackPeriod = &ONE
	} else if ctx.HASH() != nil {
		l.TemplateExpression.TemplateDataType = BASELINE
		// set default look back period to 1
		ONE := 1
		l.TemplateExpression.LookBackPeriod = &ONE
	} else if ctx.HASH_QUARTER() != nil {
		l.TemplateExpression.TemplateDataType = BASELINE_QUARTER
		// set default look back period to 1
		ONE := 1
		l.TemplateExpression.LookBackPeriod = &ONE
	} else if ctx.HASH_YEAR() != nil {
		l.TemplateExpression.TemplateDataType = BASELINE_YEAR
		// set default look back period to 1
		ONE := 1
		l.TemplateExpression.LookBackPeriod = &ONE
	} else {
		if l.TemplateExpression.LookBackPeriod == nil {
			l.TemplateExpression.TemplateDataType = CURRENT
		} else if l.TemplateExpression.TemplateDataType == "" {
			l.TemplateExpression.TemplateDataType = BASELINE
		}
	}

}

func (l *TemplateExpressionListener) ExitDataObject(ctx *template.DataObjectContext) {
	l.TemplateExpression.DataObject = ctx.IDENTIFIER().GetText()
}

func (l *TemplateExpressionListener) ExitDataObjectColumn(ctx *template.DataObjectColumnContext) {
	l.TemplateExpression.DataObjectColumn = ctx.IDENTIFIER().GetText()
}

func (l *TemplateExpressionListener) ExitSubTotal(ctx *template.SubTotalContext) {
	l.TemplateExpression.SubTotalRequired = true
}

func (l *TemplateExpressionListener) ExitRowsAfter(ctx *template.RowsAfterContext) {
	afterRows, err := strconv.ParseInt(ctx.NUMBER().GetText(), 10, 32)
	if err != nil {
		logger.Log.Infof("could not parse rows after %s - %s", ctx.NUMBER().GetText(), err)
	}
	l.TemplateExpression.SubTotalAfterRows = int(afterRows)
}

func (l *TemplateExpressionListener) EnterFilterValues(ctx *template.FilterValuesContext) {
	l.TemplateFilter = &TemplateFilter{}
}

func (l *TemplateExpressionListener) ExitFilterCol(ctx *template.FilterColContext) {
	l.TemplateFilter.Key = ctx.IDENTIFIER().GetText()
}

func (l *TemplateExpressionListener) ExitFilterColValue(ctx *template.FilterColValueContext) {
	// remove double quotes
	trimmedString := strings.TrimSpace(ctx.STRING().GetText())
	l.TemplateFilter.Value = trimmedString[1 : len(trimmedString)-2]
}

func (l *TemplateExpressionListener) ExitFilterValues(ctx *template.FilterValuesContext) {
	if ctx.FilterInColValue() != nil {
		if ctx.NOT() != nil {
			l.TemplateFilter.Operation = NOT_IN
		} else {
			l.TemplateFilter.Operation = IN
		}

		valList := make([]string, 0)
		for _, s := range ctx.FilterInColValue().GetFilterValueList() {
			trimmedString := strings.TrimSpace(s.STRING().GetText())
			valList = append(valList, trimmedString[1:len(trimmedString)-2])
		}

		l.TemplateFilter.ValueList = valList

	} else if ctx.NOT_EQUAL() != nil {
		l.TemplateFilter.Operation = NOT_EQUAL
	} else {
		l.TemplateFilter.Operation = EQUAL
	}
	l.TemplateExpression.AddTemplateExpression(l.TemplateFilter)
	l.TemplateFilter = nil
}

func (l *TemplateExpressionListener) ExitPickFirst(ctx *template.PickFirstContext) {
	l.TemplateExpression.PickFirstValue = true
}

func (l *TemplateExpressionListener) ExitLookupData(ctx *template.LookupDataContext) {
	l.TemplateExpression.LookupData = true
}

func (l *TemplateExpressionListener) ExitLookBack(ctx *template.LookBackContext) {
	lookBackPeriod, err := strconv.ParseInt(ctx.LookupBackValue().GetText(), 10, 32)
	if err != nil {
		logger.Log.Infof("could not parse rows after %s - %s", ctx.LookupBackValue().GetText(), err)
	}
	lookBackPeriodInt := int(lookBackPeriod)
	l.TemplateExpression.LookBackPeriod = &lookBackPeriodInt
}

func (l *TemplateExpressionListener) ExitDefaultValue(ctx *template.DefaultValueContext) {
	tfd := &TemplateDefaultValue{}
	trimmedString := strings.TrimSpace(ctx.GetValue().GetText())
	tfd.DefaultValue = trimmedString[1 : len(trimmedString)-2]

	if strings.EqualFold(ctx.GetDataType().GetText(), "int") {
		tfd.DataType = INTEGER
	} else if strings.EqualFold(ctx.GetDataType().GetText(), "decimal") {
		tfd.DataType = DECIMAL
	} else {
		tfd.DataType = STRING
	}
	l.TemplateExpression.DefaultValue = tfd
}
