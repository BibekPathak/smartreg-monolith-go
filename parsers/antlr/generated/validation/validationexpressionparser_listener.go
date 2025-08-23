// Code generated from ValidationExpressionParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package validation // ValidationExpressionParser
import "github.com/antlr4-go/antlr/v4"

// ValidationExpressionParserListener is a complete listener for a parse tree produced by ValidationExpressionParser.
type ValidationExpressionParserListener interface {
	antlr.ParseTreeListener

	// EnterValidationExpression is called when entering the validationExpression production.
	EnterValidationExpression(c *ValidationExpressionContext)

	// EnterParenBooleanExpression is called when entering the parenBooleanExpression production.
	EnterParenBooleanExpression(c *ParenBooleanExpressionContext)

	// EnterComparisonBooleanExpression is called when entering the comparisonBooleanExpression production.
	EnterComparisonBooleanExpression(c *ComparisonBooleanExpressionContext)

	// EnterLogicalExpression is called when entering the logicalExpression production.
	EnterLogicalExpression(c *LogicalExpressionContext)

	// EnterFunctionCallBooleanExpression is called when entering the functionCallBooleanExpression production.
	EnterFunctionCallBooleanExpression(c *FunctionCallBooleanExpressionContext)

	// EnterComparisonExpression is called when entering the comparisonExpression production.
	EnterComparisonExpression(c *ComparisonExpressionContext)

	// EnterSubArithmeticExpression is called when entering the subArithmeticExpression production.
	EnterSubArithmeticExpression(c *SubArithmeticExpressionContext)

	// EnterMulArithmeticExpression is called when entering the mulArithmeticExpression production.
	EnterMulArithmeticExpression(c *MulArithmeticExpressionContext)

	// EnterParenArithmeticExpression is called when entering the parenArithmeticExpression production.
	EnterParenArithmeticExpression(c *ParenArithmeticExpressionContext)

	// EnterAddArithmeticExpression is called when entering the addArithmeticExpression production.
	EnterAddArithmeticExpression(c *AddArithmeticExpressionContext)

	// EnterDivArithmeticExpression is called when entering the divArithmeticExpression production.
	EnterDivArithmeticExpression(c *DivArithmeticExpressionContext)

	// EnterVariableExpression is called when entering the variableExpression production.
	EnterVariableExpression(c *VariableExpressionContext)

	// EnterComparisonOperator is called when entering the comparisonOperator production.
	EnterComparisonOperator(c *ComparisonOperatorContext)

	// EnterValueExpression is called when entering the valueExpression production.
	EnterValueExpression(c *ValueExpressionContext)

	// EnterLiteralExpression is called when entering the literalExpression production.
	EnterLiteralExpression(c *LiteralExpressionContext)

	// EnterVariableNameExpression is called when entering the variableNameExpression production.
	EnterVariableNameExpression(c *VariableNameExpressionContext)

	// EnterLogicalOperator is called when entering the logicalOperator production.
	EnterLogicalOperator(c *LogicalOperatorContext)

	// EnterCheckTypeFunctionCall is called when entering the checkTypeFunctionCall production.
	EnterCheckTypeFunctionCall(c *CheckTypeFunctionCallContext)

	// EnterThresholdFunctionCall is called when entering the thresholdFunctionCall production.
	EnterThresholdFunctionCall(c *ThresholdFunctionCallContext)

	// EnterDataType is called when entering the dataType production.
	EnterDataType(c *DataTypeContext)

	// ExitValidationExpression is called when exiting the validationExpression production.
	ExitValidationExpression(c *ValidationExpressionContext)

	// ExitParenBooleanExpression is called when exiting the parenBooleanExpression production.
	ExitParenBooleanExpression(c *ParenBooleanExpressionContext)

	// ExitComparisonBooleanExpression is called when exiting the comparisonBooleanExpression production.
	ExitComparisonBooleanExpression(c *ComparisonBooleanExpressionContext)

	// ExitLogicalExpression is called when exiting the logicalExpression production.
	ExitLogicalExpression(c *LogicalExpressionContext)

	// ExitFunctionCallBooleanExpression is called when exiting the functionCallBooleanExpression production.
	ExitFunctionCallBooleanExpression(c *FunctionCallBooleanExpressionContext)

	// ExitComparisonExpression is called when exiting the comparisonExpression production.
	ExitComparisonExpression(c *ComparisonExpressionContext)

	// ExitSubArithmeticExpression is called when exiting the subArithmeticExpression production.
	ExitSubArithmeticExpression(c *SubArithmeticExpressionContext)

	// ExitMulArithmeticExpression is called when exiting the mulArithmeticExpression production.
	ExitMulArithmeticExpression(c *MulArithmeticExpressionContext)

	// ExitParenArithmeticExpression is called when exiting the parenArithmeticExpression production.
	ExitParenArithmeticExpression(c *ParenArithmeticExpressionContext)

	// ExitAddArithmeticExpression is called when exiting the addArithmeticExpression production.
	ExitAddArithmeticExpression(c *AddArithmeticExpressionContext)

	// ExitDivArithmeticExpression is called when exiting the divArithmeticExpression production.
	ExitDivArithmeticExpression(c *DivArithmeticExpressionContext)

	// ExitVariableExpression is called when exiting the variableExpression production.
	ExitVariableExpression(c *VariableExpressionContext)

	// ExitComparisonOperator is called when exiting the comparisonOperator production.
	ExitComparisonOperator(c *ComparisonOperatorContext)

	// ExitValueExpression is called when exiting the valueExpression production.
	ExitValueExpression(c *ValueExpressionContext)

	// ExitLiteralExpression is called when exiting the literalExpression production.
	ExitLiteralExpression(c *LiteralExpressionContext)

	// ExitVariableNameExpression is called when exiting the variableNameExpression production.
	ExitVariableNameExpression(c *VariableNameExpressionContext)

	// ExitLogicalOperator is called when exiting the logicalOperator production.
	ExitLogicalOperator(c *LogicalOperatorContext)

	// ExitCheckTypeFunctionCall is called when exiting the checkTypeFunctionCall production.
	ExitCheckTypeFunctionCall(c *CheckTypeFunctionCallContext)

	// ExitThresholdFunctionCall is called when exiting the thresholdFunctionCall production.
	ExitThresholdFunctionCall(c *ThresholdFunctionCallContext)

	// ExitDataType is called when exiting the dataType production.
	ExitDataType(c *DataTypeContext)
}
