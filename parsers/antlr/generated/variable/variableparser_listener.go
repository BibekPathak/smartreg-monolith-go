// Code generated from VariableParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package variable // VariableParser
import "github.com/antlr4-go/antlr/v4"

// VariableParserListener is a complete listener for a parse tree produced by VariableParser.
type VariableParserListener interface {
	antlr.ParseTreeListener

	// EnterReportVariableExpression is called when entering the reportVariableExpression production.
	EnterReportVariableExpression(c *ReportVariableExpressionContext)

	// EnterConcatValueExpression is called when entering the concatValueExpression production.
	EnterConcatValueExpression(c *ConcatValueExpressionContext)

	// EnterConditionalValueExpression is called when entering the conditionalValueExpression production.
	EnterConditionalValueExpression(c *ConditionalValueExpressionContext)

	// EnterArithMultiplyExpression is called when entering the arithMultiplyExpression production.
	EnterArithMultiplyExpression(c *ArithMultiplyExpressionContext)

	// EnterArithSubExpression is called when entering the arithSubExpression production.
	EnterArithSubExpression(c *ArithSubExpressionContext)

	// EnterFunctionCallExpression is called when entering the functionCallExpression production.
	EnterFunctionCallExpression(c *FunctionCallExpressionContext)

	// EnterSimpleExpression is called when entering the simpleExpression production.
	EnterSimpleExpression(c *SimpleExpressionContext)

	// EnterArithDivideExpression is called when entering the arithDivideExpression production.
	EnterArithDivideExpression(c *ArithDivideExpressionContext)

	// EnterUnaryExpression is called when entering the unaryExpression production.
	EnterUnaryExpression(c *UnaryExpressionContext)

	// EnterBracketExpression is called when entering the bracketExpression production.
	EnterBracketExpression(c *BracketExpressionContext)

	// EnterArithAddExpression is called when entering the arithAddExpression production.
	EnterArithAddExpression(c *ArithAddExpressionContext)

	// EnterConditionalExpression is called when entering the conditionalExpression production.
	EnterConditionalExpression(c *ConditionalExpressionContext)

	// EnterIfExpression is called when entering the ifExpression production.
	EnterIfExpression(c *IfExpressionContext)

	// EnterElseExpression is called when entering the elseExpression production.
	EnterElseExpression(c *ElseExpressionContext)

	// EnterLogicalNotExpression is called when entering the logicalNotExpression production.
	EnterLogicalNotExpression(c *LogicalNotExpressionContext)

	// EnterLogicalBracketExpression is called when entering the logicalBracketExpression production.
	EnterLogicalBracketExpression(c *LogicalBracketExpressionContext)

	// EnterLogicalCompExpression is called when entering the logicalCompExpression production.
	EnterLogicalCompExpression(c *LogicalCompExpressionContext)

	// EnterLogicalAndExpression is called when entering the logicalAndExpression production.
	EnterLogicalAndExpression(c *LogicalAndExpressionContext)

	// EnterLogicalOrExpression is called when entering the logicalOrExpression production.
	EnterLogicalOrExpression(c *LogicalOrExpressionContext)

	// EnterValueExpression is called when entering the valueExpression production.
	EnterValueExpression(c *ValueExpressionContext)

	// EnterLiteralExpression is called when entering the literalExpression production.
	EnterLiteralExpression(c *LiteralExpressionContext)

	// EnterVariableNameExpression is called when entering the variableNameExpression production.
	EnterVariableNameExpression(c *VariableNameExpressionContext)

	// EnterUserInputExpression is called when entering the userInputExpression production.
	EnterUserInputExpression(c *UserInputExpressionContext)

	// EnterTemplateExpression is called when entering the templateExpression production.
	EnterTemplateExpression(c *TemplateExpressionContext)

	// EnterLookupDataCondition is called when entering the lookupDataCondition production.
	EnterLookupDataCondition(c *LookupDataConditionContext)

	// EnterLookBackCondition is called when entering the lookBackCondition production.
	EnterLookBackCondition(c *LookBackConditionContext)

	// EnterDefaultValueCondition is called when entering the defaultValueCondition production.
	EnterDefaultValueCondition(c *DefaultValueConditionContext)

	// EnterDataObject is called when entering the dataObject production.
	EnterDataObject(c *DataObjectContext)

	// EnterDataObjectColumn is called when entering the dataObjectColumn production.
	EnterDataObjectColumn(c *DataObjectColumnContext)

	// EnterLookupData is called when entering the lookupData production.
	EnterLookupData(c *LookupDataContext)

	// EnterFilterValues is called when entering the filterValues production.
	EnterFilterValues(c *FilterValuesContext)

	// EnterFilterCol is called when entering the filterCol production.
	EnterFilterCol(c *FilterColContext)

	// EnterFilterColValue is called when entering the filterColValue production.
	EnterFilterColValue(c *FilterColValueContext)

	// EnterFilterInColValue is called when entering the filterInColValue production.
	EnterFilterInColValue(c *FilterInColValueContext)

	// EnterFilterColListValue is called when entering the filterColListValue production.
	EnterFilterColListValue(c *FilterColListValueContext)

	// EnterLookBack is called when entering the lookBack production.
	EnterLookBack(c *LookBackContext)

	// EnterLookupBackValue is called when entering the lookupBackValue production.
	EnterLookupBackValue(c *LookupBackValueContext)

	// EnterPickFirst is called when entering the pickFirst production.
	EnterPickFirst(c *PickFirstContext)

	// EnterDefaultValue is called when entering the defaultValue production.
	EnterDefaultValue(c *DefaultValueContext)

	// ExitReportVariableExpression is called when exiting the reportVariableExpression production.
	ExitReportVariableExpression(c *ReportVariableExpressionContext)

	// ExitConcatValueExpression is called when exiting the concatValueExpression production.
	ExitConcatValueExpression(c *ConcatValueExpressionContext)

	// ExitConditionalValueExpression is called when exiting the conditionalValueExpression production.
	ExitConditionalValueExpression(c *ConditionalValueExpressionContext)

	// ExitArithMultiplyExpression is called when exiting the arithMultiplyExpression production.
	ExitArithMultiplyExpression(c *ArithMultiplyExpressionContext)

	// ExitArithSubExpression is called when exiting the arithSubExpression production.
	ExitArithSubExpression(c *ArithSubExpressionContext)

	// ExitFunctionCallExpression is called when exiting the functionCallExpression production.
	ExitFunctionCallExpression(c *FunctionCallExpressionContext)

	// ExitSimpleExpression is called when exiting the simpleExpression production.
	ExitSimpleExpression(c *SimpleExpressionContext)

	// ExitArithDivideExpression is called when exiting the arithDivideExpression production.
	ExitArithDivideExpression(c *ArithDivideExpressionContext)

	// ExitUnaryExpression is called when exiting the unaryExpression production.
	ExitUnaryExpression(c *UnaryExpressionContext)

	// ExitBracketExpression is called when exiting the bracketExpression production.
	ExitBracketExpression(c *BracketExpressionContext)

	// ExitArithAddExpression is called when exiting the arithAddExpression production.
	ExitArithAddExpression(c *ArithAddExpressionContext)

	// ExitConditionalExpression is called when exiting the conditionalExpression production.
	ExitConditionalExpression(c *ConditionalExpressionContext)

	// ExitIfExpression is called when exiting the ifExpression production.
	ExitIfExpression(c *IfExpressionContext)

	// ExitElseExpression is called when exiting the elseExpression production.
	ExitElseExpression(c *ElseExpressionContext)

	// ExitLogicalNotExpression is called when exiting the logicalNotExpression production.
	ExitLogicalNotExpression(c *LogicalNotExpressionContext)

	// ExitLogicalBracketExpression is called when exiting the logicalBracketExpression production.
	ExitLogicalBracketExpression(c *LogicalBracketExpressionContext)

	// ExitLogicalCompExpression is called when exiting the logicalCompExpression production.
	ExitLogicalCompExpression(c *LogicalCompExpressionContext)

	// ExitLogicalAndExpression is called when exiting the logicalAndExpression production.
	ExitLogicalAndExpression(c *LogicalAndExpressionContext)

	// ExitLogicalOrExpression is called when exiting the logicalOrExpression production.
	ExitLogicalOrExpression(c *LogicalOrExpressionContext)

	// ExitValueExpression is called when exiting the valueExpression production.
	ExitValueExpression(c *ValueExpressionContext)

	// ExitLiteralExpression is called when exiting the literalExpression production.
	ExitLiteralExpression(c *LiteralExpressionContext)

	// ExitVariableNameExpression is called when exiting the variableNameExpression production.
	ExitVariableNameExpression(c *VariableNameExpressionContext)

	// ExitUserInputExpression is called when exiting the userInputExpression production.
	ExitUserInputExpression(c *UserInputExpressionContext)

	// ExitTemplateExpression is called when exiting the templateExpression production.
	ExitTemplateExpression(c *TemplateExpressionContext)

	// ExitLookupDataCondition is called when exiting the lookupDataCondition production.
	ExitLookupDataCondition(c *LookupDataConditionContext)

	// ExitLookBackCondition is called when exiting the lookBackCondition production.
	ExitLookBackCondition(c *LookBackConditionContext)

	// ExitDefaultValueCondition is called when exiting the defaultValueCondition production.
	ExitDefaultValueCondition(c *DefaultValueConditionContext)

	// ExitDataObject is called when exiting the dataObject production.
	ExitDataObject(c *DataObjectContext)

	// ExitDataObjectColumn is called when exiting the dataObjectColumn production.
	ExitDataObjectColumn(c *DataObjectColumnContext)

	// ExitLookupData is called when exiting the lookupData production.
	ExitLookupData(c *LookupDataContext)

	// ExitFilterValues is called when exiting the filterValues production.
	ExitFilterValues(c *FilterValuesContext)

	// ExitFilterCol is called when exiting the filterCol production.
	ExitFilterCol(c *FilterColContext)

	// ExitFilterColValue is called when exiting the filterColValue production.
	ExitFilterColValue(c *FilterColValueContext)

	// ExitFilterInColValue is called when exiting the filterInColValue production.
	ExitFilterInColValue(c *FilterInColValueContext)

	// ExitFilterColListValue is called when exiting the filterColListValue production.
	ExitFilterColListValue(c *FilterColListValueContext)

	// ExitLookBack is called when exiting the lookBack production.
	ExitLookBack(c *LookBackContext)

	// ExitLookupBackValue is called when exiting the lookupBackValue production.
	ExitLookupBackValue(c *LookupBackValueContext)

	// ExitPickFirst is called when exiting the pickFirst production.
	ExitPickFirst(c *PickFirstContext)

	// ExitDefaultValue is called when exiting the defaultValue production.
	ExitDefaultValue(c *DefaultValueContext)
}
