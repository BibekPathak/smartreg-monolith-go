// Code generated from ValidationExpressionParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package validation // ValidationExpressionParser
import "github.com/antlr4-go/antlr/v4"

// BaseValidationExpressionParserListener is a complete listener for a parse tree produced by ValidationExpressionParser.
type BaseValidationExpressionParserListener struct{}

var _ ValidationExpressionParserListener = &BaseValidationExpressionParserListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseValidationExpressionParserListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseValidationExpressionParserListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseValidationExpressionParserListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseValidationExpressionParserListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterValidationExpression is called when production validationExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterValidationExpression(ctx *ValidationExpressionContext) {
}

// ExitValidationExpression is called when production validationExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitValidationExpression(ctx *ValidationExpressionContext) {
}

// EnterParenBooleanExpression is called when production parenBooleanExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterParenBooleanExpression(ctx *ParenBooleanExpressionContext) {
}

// ExitParenBooleanExpression is called when production parenBooleanExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitParenBooleanExpression(ctx *ParenBooleanExpressionContext) {
}

// EnterComparisonBooleanExpression is called when production comparisonBooleanExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterComparisonBooleanExpression(ctx *ComparisonBooleanExpressionContext) {
}

// ExitComparisonBooleanExpression is called when production comparisonBooleanExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitComparisonBooleanExpression(ctx *ComparisonBooleanExpressionContext) {
}

// EnterLogicalExpression is called when production logicalExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterLogicalExpression(ctx *LogicalExpressionContext) {
}

// ExitLogicalExpression is called when production logicalExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitLogicalExpression(ctx *LogicalExpressionContext) {
}

// EnterFunctionCallBooleanExpression is called when production functionCallBooleanExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterFunctionCallBooleanExpression(ctx *FunctionCallBooleanExpressionContext) {
}

// ExitFunctionCallBooleanExpression is called when production functionCallBooleanExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitFunctionCallBooleanExpression(ctx *FunctionCallBooleanExpressionContext) {
}

// EnterComparisonExpression is called when production comparisonExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterComparisonExpression(ctx *ComparisonExpressionContext) {
}

// ExitComparisonExpression is called when production comparisonExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitComparisonExpression(ctx *ComparisonExpressionContext) {
}

// EnterSubArithmeticExpression is called when production subArithmeticExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterSubArithmeticExpression(ctx *SubArithmeticExpressionContext) {
}

// ExitSubArithmeticExpression is called when production subArithmeticExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitSubArithmeticExpression(ctx *SubArithmeticExpressionContext) {
}

// EnterMulArithmeticExpression is called when production mulArithmeticExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterMulArithmeticExpression(ctx *MulArithmeticExpressionContext) {
}

// ExitMulArithmeticExpression is called when production mulArithmeticExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitMulArithmeticExpression(ctx *MulArithmeticExpressionContext) {
}

// EnterParenArithmeticExpression is called when production parenArithmeticExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterParenArithmeticExpression(ctx *ParenArithmeticExpressionContext) {
}

// ExitParenArithmeticExpression is called when production parenArithmeticExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitParenArithmeticExpression(ctx *ParenArithmeticExpressionContext) {
}

// EnterAddArithmeticExpression is called when production addArithmeticExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterAddArithmeticExpression(ctx *AddArithmeticExpressionContext) {
}

// ExitAddArithmeticExpression is called when production addArithmeticExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitAddArithmeticExpression(ctx *AddArithmeticExpressionContext) {
}

// EnterDivArithmeticExpression is called when production divArithmeticExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterDivArithmeticExpression(ctx *DivArithmeticExpressionContext) {
}

// ExitDivArithmeticExpression is called when production divArithmeticExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitDivArithmeticExpression(ctx *DivArithmeticExpressionContext) {
}

// EnterVariableExpression is called when production variableExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterVariableExpression(ctx *VariableExpressionContext) {
}

// ExitVariableExpression is called when production variableExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitVariableExpression(ctx *VariableExpressionContext) {
}

// EnterComparisonOperator is called when production comparisonOperator is entered.
func (s *BaseValidationExpressionParserListener) EnterComparisonOperator(ctx *ComparisonOperatorContext) {
}

// ExitComparisonOperator is called when production comparisonOperator is exited.
func (s *BaseValidationExpressionParserListener) ExitComparisonOperator(ctx *ComparisonOperatorContext) {
}

// EnterValueExpression is called when production valueExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterValueExpression(ctx *ValueExpressionContext) {}

// ExitValueExpression is called when production valueExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitValueExpression(ctx *ValueExpressionContext) {}

// EnterLiteralExpression is called when production literalExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterLiteralExpression(ctx *LiteralExpressionContext) {
}

// ExitLiteralExpression is called when production literalExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitLiteralExpression(ctx *LiteralExpressionContext) {
}

// EnterVariableNameExpression is called when production variableNameExpression is entered.
func (s *BaseValidationExpressionParserListener) EnterVariableNameExpression(ctx *VariableNameExpressionContext) {
}

// ExitVariableNameExpression is called when production variableNameExpression is exited.
func (s *BaseValidationExpressionParserListener) ExitVariableNameExpression(ctx *VariableNameExpressionContext) {
}

// EnterLogicalOperator is called when production logicalOperator is entered.
func (s *BaseValidationExpressionParserListener) EnterLogicalOperator(ctx *LogicalOperatorContext) {}

// ExitLogicalOperator is called when production logicalOperator is exited.
func (s *BaseValidationExpressionParserListener) ExitLogicalOperator(ctx *LogicalOperatorContext) {}

// EnterCheckTypeFunctionCall is called when production checkTypeFunctionCall is entered.
func (s *BaseValidationExpressionParserListener) EnterCheckTypeFunctionCall(ctx *CheckTypeFunctionCallContext) {
}

// ExitCheckTypeFunctionCall is called when production checkTypeFunctionCall is exited.
func (s *BaseValidationExpressionParserListener) ExitCheckTypeFunctionCall(ctx *CheckTypeFunctionCallContext) {
}

// EnterThresholdFunctionCall is called when production thresholdFunctionCall is entered.
func (s *BaseValidationExpressionParserListener) EnterThresholdFunctionCall(ctx *ThresholdFunctionCallContext) {
}

// ExitThresholdFunctionCall is called when production thresholdFunctionCall is exited.
func (s *BaseValidationExpressionParserListener) ExitThresholdFunctionCall(ctx *ThresholdFunctionCallContext) {
}

// EnterDataType is called when production dataType is entered.
func (s *BaseValidationExpressionParserListener) EnterDataType(ctx *DataTypeContext) {}

// ExitDataType is called when production dataType is exited.
func (s *BaseValidationExpressionParserListener) ExitDataType(ctx *DataTypeContext) {}
