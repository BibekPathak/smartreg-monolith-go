// Code generated from VariableParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package variable // VariableParser
import "github.com/antlr4-go/antlr/v4"

type BaseVariableParserVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseVariableParserVisitor) VisitReportVariableExpression(ctx *ReportVariableExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitConcatValueExpression(ctx *ConcatValueExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitConditionalValueExpression(ctx *ConditionalValueExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitArithMultiplyExpression(ctx *ArithMultiplyExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitArithSubExpression(ctx *ArithSubExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitFunctionCallExpression(ctx *FunctionCallExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitSimpleExpression(ctx *SimpleExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitArithDivideExpression(ctx *ArithDivideExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitUnaryExpression(ctx *UnaryExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitBracketExpression(ctx *BracketExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitArithAddExpression(ctx *ArithAddExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitConditionalExpression(ctx *ConditionalExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitIfExpression(ctx *IfExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitElseExpression(ctx *ElseExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLogicalNotExpression(ctx *LogicalNotExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLogicalBracketExpression(ctx *LogicalBracketExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLogicalCompExpression(ctx *LogicalCompExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLogicalAndExpression(ctx *LogicalAndExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLogicalOrExpression(ctx *LogicalOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitValueExpression(ctx *ValueExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLiteralExpression(ctx *LiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitVariableNameExpression(ctx *VariableNameExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitUserInputExpression(ctx *UserInputExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitTemplateExpression(ctx *TemplateExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLookupDataCondition(ctx *LookupDataConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLookBackCondition(ctx *LookBackConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitDefaultValueCondition(ctx *DefaultValueConditionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitDataObject(ctx *DataObjectContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitDataObjectColumn(ctx *DataObjectColumnContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLookupData(ctx *LookupDataContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitFilterValues(ctx *FilterValuesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitFilterCol(ctx *FilterColContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitFilterColValue(ctx *FilterColValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitFilterInColValue(ctx *FilterInColValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitFilterColListValue(ctx *FilterColListValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLookBack(ctx *LookBackContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitLookupBackValue(ctx *LookupBackValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitPickFirst(ctx *PickFirstContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseVariableParserVisitor) VisitDefaultValue(ctx *DefaultValueContext) interface{} {
	return v.VisitChildren(ctx)
}
