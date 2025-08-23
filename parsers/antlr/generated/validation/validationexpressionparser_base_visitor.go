// Code generated from ValidationExpressionParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package validation // ValidationExpressionParser
import "github.com/antlr4-go/antlr/v4"

type BaseValidationExpressionParserVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseValidationExpressionParserVisitor) VisitValidationExpression(ctx *ValidationExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitParenBooleanExpression(ctx *ParenBooleanExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitComparisonBooleanExpression(ctx *ComparisonBooleanExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitLogicalExpression(ctx *LogicalExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitFunctionCallBooleanExpression(ctx *FunctionCallBooleanExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitComparisonExpression(ctx *ComparisonExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitSubArithmeticExpression(ctx *SubArithmeticExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitMulArithmeticExpression(ctx *MulArithmeticExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitParenArithmeticExpression(ctx *ParenArithmeticExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitAddArithmeticExpression(ctx *AddArithmeticExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitDivArithmeticExpression(ctx *DivArithmeticExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitVariableExpression(ctx *VariableExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitComparisonOperator(ctx *ComparisonOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitValueExpression(ctx *ValueExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitLiteralExpression(ctx *LiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitVariableNameExpression(ctx *VariableNameExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitLogicalOperator(ctx *LogicalOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitCheckTypeFunctionCall(ctx *CheckTypeFunctionCallContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitThresholdFunctionCall(ctx *ThresholdFunctionCallContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseValidationExpressionParserVisitor) VisitDataType(ctx *DataTypeContext) interface{} {
	return v.VisitChildren(ctx)
}
