// Code generated from VariableParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package variable // VariableParser
import "github.com/antlr4-go/antlr/v4"

// BaseVariableParserListener is a complete listener for a parse tree produced by VariableParser.
type BaseVariableParserListener struct{}

var _ VariableParserListener = &BaseVariableParserListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseVariableParserListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseVariableParserListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseVariableParserListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseVariableParserListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterReportVariableExpression is called when production reportVariableExpression is entered.
func (s *BaseVariableParserListener) EnterReportVariableExpression(ctx *ReportVariableExpressionContext) {
}

// ExitReportVariableExpression is called when production reportVariableExpression is exited.
func (s *BaseVariableParserListener) ExitReportVariableExpression(ctx *ReportVariableExpressionContext) {
}

// EnterConcatValueExpression is called when production concatValueExpression is entered.
func (s *BaseVariableParserListener) EnterConcatValueExpression(ctx *ConcatValueExpressionContext) {}

// ExitConcatValueExpression is called when production concatValueExpression is exited.
func (s *BaseVariableParserListener) ExitConcatValueExpression(ctx *ConcatValueExpressionContext) {}

// EnterConditionalValueExpression is called when production conditionalValueExpression is entered.
func (s *BaseVariableParserListener) EnterConditionalValueExpression(ctx *ConditionalValueExpressionContext) {
}

// ExitConditionalValueExpression is called when production conditionalValueExpression is exited.
func (s *BaseVariableParserListener) ExitConditionalValueExpression(ctx *ConditionalValueExpressionContext) {
}

// EnterArithMultiplyExpression is called when production arithMultiplyExpression is entered.
func (s *BaseVariableParserListener) EnterArithMultiplyExpression(ctx *ArithMultiplyExpressionContext) {
}

// ExitArithMultiplyExpression is called when production arithMultiplyExpression is exited.
func (s *BaseVariableParserListener) ExitArithMultiplyExpression(ctx *ArithMultiplyExpressionContext) {
}

// EnterArithSubExpression is called when production arithSubExpression is entered.
func (s *BaseVariableParserListener) EnterArithSubExpression(ctx *ArithSubExpressionContext) {}

// ExitArithSubExpression is called when production arithSubExpression is exited.
func (s *BaseVariableParserListener) ExitArithSubExpression(ctx *ArithSubExpressionContext) {}

// EnterFunctionCallExpression is called when production functionCallExpression is entered.
func (s *BaseVariableParserListener) EnterFunctionCallExpression(ctx *FunctionCallExpressionContext) {
}

// ExitFunctionCallExpression is called when production functionCallExpression is exited.
func (s *BaseVariableParserListener) ExitFunctionCallExpression(ctx *FunctionCallExpressionContext) {}

// EnterSimpleExpression is called when production simpleExpression is entered.
func (s *BaseVariableParserListener) EnterSimpleExpression(ctx *SimpleExpressionContext) {}

// ExitSimpleExpression is called when production simpleExpression is exited.
func (s *BaseVariableParserListener) ExitSimpleExpression(ctx *SimpleExpressionContext) {}

// EnterArithDivideExpression is called when production arithDivideExpression is entered.
func (s *BaseVariableParserListener) EnterArithDivideExpression(ctx *ArithDivideExpressionContext) {}

// ExitArithDivideExpression is called when production arithDivideExpression is exited.
func (s *BaseVariableParserListener) ExitArithDivideExpression(ctx *ArithDivideExpressionContext) {}

// EnterUnaryExpression is called when production unaryExpression is entered.
func (s *BaseVariableParserListener) EnterUnaryExpression(ctx *UnaryExpressionContext) {}

// ExitUnaryExpression is called when production unaryExpression is exited.
func (s *BaseVariableParserListener) ExitUnaryExpression(ctx *UnaryExpressionContext) {}

// EnterBracketExpression is called when production bracketExpression is entered.
func (s *BaseVariableParserListener) EnterBracketExpression(ctx *BracketExpressionContext) {}

// ExitBracketExpression is called when production bracketExpression is exited.
func (s *BaseVariableParserListener) ExitBracketExpression(ctx *BracketExpressionContext) {}

// EnterArithAddExpression is called when production arithAddExpression is entered.
func (s *BaseVariableParserListener) EnterArithAddExpression(ctx *ArithAddExpressionContext) {}

// ExitArithAddExpression is called when production arithAddExpression is exited.
func (s *BaseVariableParserListener) ExitArithAddExpression(ctx *ArithAddExpressionContext) {}

// EnterConditionalExpression is called when production conditionalExpression is entered.
func (s *BaseVariableParserListener) EnterConditionalExpression(ctx *ConditionalExpressionContext) {}

// ExitConditionalExpression is called when production conditionalExpression is exited.
func (s *BaseVariableParserListener) ExitConditionalExpression(ctx *ConditionalExpressionContext) {}

// EnterIfExpression is called when production ifExpression is entered.
func (s *BaseVariableParserListener) EnterIfExpression(ctx *IfExpressionContext) {}

// ExitIfExpression is called when production ifExpression is exited.
func (s *BaseVariableParserListener) ExitIfExpression(ctx *IfExpressionContext) {}

// EnterElseExpression is called when production elseExpression is entered.
func (s *BaseVariableParserListener) EnterElseExpression(ctx *ElseExpressionContext) {}

// ExitElseExpression is called when production elseExpression is exited.
func (s *BaseVariableParserListener) ExitElseExpression(ctx *ElseExpressionContext) {}

// EnterLogicalNotExpression is called when production logicalNotExpression is entered.
func (s *BaseVariableParserListener) EnterLogicalNotExpression(ctx *LogicalNotExpressionContext) {}

// ExitLogicalNotExpression is called when production logicalNotExpression is exited.
func (s *BaseVariableParserListener) ExitLogicalNotExpression(ctx *LogicalNotExpressionContext) {}

// EnterLogicalBracketExpression is called when production logicalBracketExpression is entered.
func (s *BaseVariableParserListener) EnterLogicalBracketExpression(ctx *LogicalBracketExpressionContext) {
}

// ExitLogicalBracketExpression is called when production logicalBracketExpression is exited.
func (s *BaseVariableParserListener) ExitLogicalBracketExpression(ctx *LogicalBracketExpressionContext) {
}

// EnterLogicalCompExpression is called when production logicalCompExpression is entered.
func (s *BaseVariableParserListener) EnterLogicalCompExpression(ctx *LogicalCompExpressionContext) {}

// ExitLogicalCompExpression is called when production logicalCompExpression is exited.
func (s *BaseVariableParserListener) ExitLogicalCompExpression(ctx *LogicalCompExpressionContext) {}

// EnterLogicalAndExpression is called when production logicalAndExpression is entered.
func (s *BaseVariableParserListener) EnterLogicalAndExpression(ctx *LogicalAndExpressionContext) {}

// ExitLogicalAndExpression is called when production logicalAndExpression is exited.
func (s *BaseVariableParserListener) ExitLogicalAndExpression(ctx *LogicalAndExpressionContext) {}

// EnterLogicalOrExpression is called when production logicalOrExpression is entered.
func (s *BaseVariableParserListener) EnterLogicalOrExpression(ctx *LogicalOrExpressionContext) {}

// ExitLogicalOrExpression is called when production logicalOrExpression is exited.
func (s *BaseVariableParserListener) ExitLogicalOrExpression(ctx *LogicalOrExpressionContext) {}

// EnterValueExpression is called when production valueExpression is entered.
func (s *BaseVariableParserListener) EnterValueExpression(ctx *ValueExpressionContext) {}

// ExitValueExpression is called when production valueExpression is exited.
func (s *BaseVariableParserListener) ExitValueExpression(ctx *ValueExpressionContext) {}

// EnterLiteralExpression is called when production literalExpression is entered.
func (s *BaseVariableParserListener) EnterLiteralExpression(ctx *LiteralExpressionContext) {}

// ExitLiteralExpression is called when production literalExpression is exited.
func (s *BaseVariableParserListener) ExitLiteralExpression(ctx *LiteralExpressionContext) {}

// EnterVariableNameExpression is called when production variableNameExpression is entered.
func (s *BaseVariableParserListener) EnterVariableNameExpression(ctx *VariableNameExpressionContext) {
}

// ExitVariableNameExpression is called when production variableNameExpression is exited.
func (s *BaseVariableParserListener) ExitVariableNameExpression(ctx *VariableNameExpressionContext) {}

// EnterUserInputExpression is called when production userInputExpression is entered.
func (s *BaseVariableParserListener) EnterUserInputExpression(ctx *UserInputExpressionContext) {}

// ExitUserInputExpression is called when production userInputExpression is exited.
func (s *BaseVariableParserListener) ExitUserInputExpression(ctx *UserInputExpressionContext) {}

// EnterTemplateExpression is called when production templateExpression is entered.
func (s *BaseVariableParserListener) EnterTemplateExpression(ctx *TemplateExpressionContext) {}

// ExitTemplateExpression is called when production templateExpression is exited.
func (s *BaseVariableParserListener) ExitTemplateExpression(ctx *TemplateExpressionContext) {}

// EnterLookupDataCondition is called when production lookupDataCondition is entered.
func (s *BaseVariableParserListener) EnterLookupDataCondition(ctx *LookupDataConditionContext) {}

// ExitLookupDataCondition is called when production lookupDataCondition is exited.
func (s *BaseVariableParserListener) ExitLookupDataCondition(ctx *LookupDataConditionContext) {}

// EnterLookBackCondition is called when production lookBackCondition is entered.
func (s *BaseVariableParserListener) EnterLookBackCondition(ctx *LookBackConditionContext) {}

// ExitLookBackCondition is called when production lookBackCondition is exited.
func (s *BaseVariableParserListener) ExitLookBackCondition(ctx *LookBackConditionContext) {}

// EnterDefaultValueCondition is called when production defaultValueCondition is entered.
func (s *BaseVariableParserListener) EnterDefaultValueCondition(ctx *DefaultValueConditionContext) {}

// ExitDefaultValueCondition is called when production defaultValueCondition is exited.
func (s *BaseVariableParserListener) ExitDefaultValueCondition(ctx *DefaultValueConditionContext) {}

// EnterDataObject is called when production dataObject is entered.
func (s *BaseVariableParserListener) EnterDataObject(ctx *DataObjectContext) {}

// ExitDataObject is called when production dataObject is exited.
func (s *BaseVariableParserListener) ExitDataObject(ctx *DataObjectContext) {}

// EnterDataObjectColumn is called when production dataObjectColumn is entered.
func (s *BaseVariableParserListener) EnterDataObjectColumn(ctx *DataObjectColumnContext) {}

// ExitDataObjectColumn is called when production dataObjectColumn is exited.
func (s *BaseVariableParserListener) ExitDataObjectColumn(ctx *DataObjectColumnContext) {}

// EnterLookupData is called when production lookupData is entered.
func (s *BaseVariableParserListener) EnterLookupData(ctx *LookupDataContext) {}

// ExitLookupData is called when production lookupData is exited.
func (s *BaseVariableParserListener) ExitLookupData(ctx *LookupDataContext) {}

// EnterFilterValues is called when production filterValues is entered.
func (s *BaseVariableParserListener) EnterFilterValues(ctx *FilterValuesContext) {}

// ExitFilterValues is called when production filterValues is exited.
func (s *BaseVariableParserListener) ExitFilterValues(ctx *FilterValuesContext) {}

// EnterFilterCol is called when production filterCol is entered.
func (s *BaseVariableParserListener) EnterFilterCol(ctx *FilterColContext) {}

// ExitFilterCol is called when production filterCol is exited.
func (s *BaseVariableParserListener) ExitFilterCol(ctx *FilterColContext) {}

// EnterFilterColValue is called when production filterColValue is entered.
func (s *BaseVariableParserListener) EnterFilterColValue(ctx *FilterColValueContext) {}

// ExitFilterColValue is called when production filterColValue is exited.
func (s *BaseVariableParserListener) ExitFilterColValue(ctx *FilterColValueContext) {}

// EnterFilterInColValue is called when production filterInColValue is entered.
func (s *BaseVariableParserListener) EnterFilterInColValue(ctx *FilterInColValueContext) {}

// ExitFilterInColValue is called when production filterInColValue is exited.
func (s *BaseVariableParserListener) ExitFilterInColValue(ctx *FilterInColValueContext) {}

// EnterFilterColListValue is called when production filterColListValue is entered.
func (s *BaseVariableParserListener) EnterFilterColListValue(ctx *FilterColListValueContext) {}

// ExitFilterColListValue is called when production filterColListValue is exited.
func (s *BaseVariableParserListener) ExitFilterColListValue(ctx *FilterColListValueContext) {}

// EnterLookBack is called when production lookBack is entered.
func (s *BaseVariableParserListener) EnterLookBack(ctx *LookBackContext) {}

// ExitLookBack is called when production lookBack is exited.
func (s *BaseVariableParserListener) ExitLookBack(ctx *LookBackContext) {}

// EnterLookupBackValue is called when production lookupBackValue is entered.
func (s *BaseVariableParserListener) EnterLookupBackValue(ctx *LookupBackValueContext) {}

// ExitLookupBackValue is called when production lookupBackValue is exited.
func (s *BaseVariableParserListener) ExitLookupBackValue(ctx *LookupBackValueContext) {}

// EnterPickFirst is called when production pickFirst is entered.
func (s *BaseVariableParserListener) EnterPickFirst(ctx *PickFirstContext) {}

// ExitPickFirst is called when production pickFirst is exited.
func (s *BaseVariableParserListener) ExitPickFirst(ctx *PickFirstContext) {}

// EnterDefaultValue is called when production defaultValue is entered.
func (s *BaseVariableParserListener) EnterDefaultValue(ctx *DefaultValueContext) {}

// ExitDefaultValue is called when production defaultValue is exited.
func (s *BaseVariableParserListener) ExitDefaultValue(ctx *DefaultValueContext) {}
