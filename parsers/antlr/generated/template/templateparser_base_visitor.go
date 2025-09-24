// Code generated from TemplateParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package template // TemplateParser
import "github.com/antlr4-go/antlr/v4"

type BaseTemplateParserVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseTemplateParserVisitor) VisitTemplateExpression(ctx *TemplateExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitVariableNameExpression(ctx *VariableNameExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitSubTotalCondition(ctx *SubTotalConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitLookupDataCondition(ctx *LookupDataConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitFilterCondition(ctx *FilterConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitLookBackCondition(ctx *LookBackConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitDefaultValueCondition(ctx *DefaultValueConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitDataObject(ctx *DataObjectContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitDataObjectColumn(ctx *DataObjectColumnContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitSubTotal(ctx *SubTotalContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitRowsAfter(ctx *RowsAfterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitFilter(ctx *FilterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitFilterValues(ctx *FilterValuesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitFilterCol(ctx *FilterColContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitFilterColValue(ctx *FilterColValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitFilterInColValue(ctx *FilterInColValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitFilterColListValue(ctx *FilterColListValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitLookupData(ctx *LookupDataContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitLookBack(ctx *LookBackContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitLookupBackValue(ctx *LookupBackValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitPickFirst(ctx *PickFirstContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseTemplateParserVisitor) VisitDefaultValue(ctx *DefaultValueContext) interface{} {
	return v.VisitChildren(ctx)
}
