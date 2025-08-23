// Code generated from VariableParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package variable // VariableParser
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by VariableParser.
type VariableParserVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by VariableParser#reportVariableExpression.
	VisitReportVariableExpression(ctx *ReportVariableExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#concatValueExpression.
	VisitConcatValueExpression(ctx *ConcatValueExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#conditionalValueExpression.
	VisitConditionalValueExpression(ctx *ConditionalValueExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#arithMultiplyExpression.
	VisitArithMultiplyExpression(ctx *ArithMultiplyExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#arithSubExpression.
	VisitArithSubExpression(ctx *ArithSubExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#functionCallExpression.
	VisitFunctionCallExpression(ctx *FunctionCallExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#simpleExpression.
	VisitSimpleExpression(ctx *SimpleExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#arithDivideExpression.
	VisitArithDivideExpression(ctx *ArithDivideExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#unaryExpression.
	VisitUnaryExpression(ctx *UnaryExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#bracketExpression.
	VisitBracketExpression(ctx *BracketExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#arithAddExpression.
	VisitArithAddExpression(ctx *ArithAddExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#conditionalExpression.
	VisitConditionalExpression(ctx *ConditionalExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#ifExpression.
	VisitIfExpression(ctx *IfExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#elseExpression.
	VisitElseExpression(ctx *ElseExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#logicalNotExpression.
	VisitLogicalNotExpression(ctx *LogicalNotExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#logicalBracketExpression.
	VisitLogicalBracketExpression(ctx *LogicalBracketExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#logicalCompExpression.
	VisitLogicalCompExpression(ctx *LogicalCompExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#logicalAndExpression.
	VisitLogicalAndExpression(ctx *LogicalAndExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#logicalOrExpression.
	VisitLogicalOrExpression(ctx *LogicalOrExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#valueExpression.
	VisitValueExpression(ctx *ValueExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#literalExpression.
	VisitLiteralExpression(ctx *LiteralExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#variableNameExpression.
	VisitVariableNameExpression(ctx *VariableNameExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#userInputExpression.
	VisitUserInputExpression(ctx *UserInputExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#templateExpression.
	VisitTemplateExpression(ctx *TemplateExpressionContext) interface{}

	// Visit a parse tree produced by VariableParser#lookupDataCondition.
	VisitLookupDataCondition(ctx *LookupDataConditionContext) interface{}

	// Visit a parse tree produced by VariableParser#lookBackCondition.
	VisitLookBackCondition(ctx *LookBackConditionContext) interface{}

	// Visit a parse tree produced by VariableParser#defaultValueCondition.
	VisitDefaultValueCondition(ctx *DefaultValueConditionContext) interface{}

	// Visit a parse tree produced by VariableParser#dataObject.
	VisitDataObject(ctx *DataObjectContext) interface{}

	// Visit a parse tree produced by VariableParser#dataObjectColumn.
	VisitDataObjectColumn(ctx *DataObjectColumnContext) interface{}

	// Visit a parse tree produced by VariableParser#lookupData.
	VisitLookupData(ctx *LookupDataContext) interface{}

	// Visit a parse tree produced by VariableParser#filterValues.
	VisitFilterValues(ctx *FilterValuesContext) interface{}

	// Visit a parse tree produced by VariableParser#filterCol.
	VisitFilterCol(ctx *FilterColContext) interface{}

	// Visit a parse tree produced by VariableParser#filterColValue.
	VisitFilterColValue(ctx *FilterColValueContext) interface{}

	// Visit a parse tree produced by VariableParser#filterInColValue.
	VisitFilterInColValue(ctx *FilterInColValueContext) interface{}

	// Visit a parse tree produced by VariableParser#filterColListValue.
	VisitFilterColListValue(ctx *FilterColListValueContext) interface{}

	// Visit a parse tree produced by VariableParser#lookBack.
	VisitLookBack(ctx *LookBackContext) interface{}

	// Visit a parse tree produced by VariableParser#lookupBackValue.
	VisitLookupBackValue(ctx *LookupBackValueContext) interface{}

	// Visit a parse tree produced by VariableParser#pickFirst.
	VisitPickFirst(ctx *PickFirstContext) interface{}

	// Visit a parse tree produced by VariableParser#defaultValue.
	VisitDefaultValue(ctx *DefaultValueContext) interface{}
}
