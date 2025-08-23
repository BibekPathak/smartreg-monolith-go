// Code generated from ValidationExpressionParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package validation // ValidationExpressionParser
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by ValidationExpressionParser.
type ValidationExpressionParserVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by ValidationExpressionParser#validationExpression.
	VisitValidationExpression(ctx *ValidationExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#parenBooleanExpression.
	VisitParenBooleanExpression(ctx *ParenBooleanExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#comparisonBooleanExpression.
	VisitComparisonBooleanExpression(ctx *ComparisonBooleanExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#logicalExpression.
	VisitLogicalExpression(ctx *LogicalExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#functionCallBooleanExpression.
	VisitFunctionCallBooleanExpression(ctx *FunctionCallBooleanExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#comparisonExpression.
	VisitComparisonExpression(ctx *ComparisonExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#subArithmeticExpression.
	VisitSubArithmeticExpression(ctx *SubArithmeticExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#mulArithmeticExpression.
	VisitMulArithmeticExpression(ctx *MulArithmeticExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#parenArithmeticExpression.
	VisitParenArithmeticExpression(ctx *ParenArithmeticExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#addArithmeticExpression.
	VisitAddArithmeticExpression(ctx *AddArithmeticExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#divArithmeticExpression.
	VisitDivArithmeticExpression(ctx *DivArithmeticExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#variableExpression.
	VisitVariableExpression(ctx *VariableExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#comparisonOperator.
	VisitComparisonOperator(ctx *ComparisonOperatorContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#valueExpression.
	VisitValueExpression(ctx *ValueExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#literalExpression.
	VisitLiteralExpression(ctx *LiteralExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#variableNameExpression.
	VisitVariableNameExpression(ctx *VariableNameExpressionContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#logicalOperator.
	VisitLogicalOperator(ctx *LogicalOperatorContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#checkTypeFunctionCall.
	VisitCheckTypeFunctionCall(ctx *CheckTypeFunctionCallContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#thresholdFunctionCall.
	VisitThresholdFunctionCall(ctx *ThresholdFunctionCallContext) interface{}

	// Visit a parse tree produced by ValidationExpressionParser#dataType.
	VisitDataType(ctx *DataTypeContext) interface{}
}
