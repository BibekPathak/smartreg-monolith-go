// Code generated from TemplateParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package template // TemplateParser
import "github.com/antlr4-go/antlr/v4"

// BaseTemplateParserListener is a complete listener for a parse tree produced by TemplateParser.
type BaseTemplateParserListener struct{}

var _ TemplateParserListener = &BaseTemplateParserListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseTemplateParserListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseTemplateParserListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseTemplateParserListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseTemplateParserListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterTemplateExpression is called when production templateExpression is entered.
func (s *BaseTemplateParserListener) EnterTemplateExpression(ctx *TemplateExpressionContext) {}

// ExitTemplateExpression is called when production templateExpression is exited.
func (s *BaseTemplateParserListener) ExitTemplateExpression(ctx *TemplateExpressionContext) {}

// EnterVariableNameExpression is called when production variableNameExpression is entered.
func (s *BaseTemplateParserListener) EnterVariableNameExpression(ctx *VariableNameExpressionContext) {
}

// ExitVariableNameExpression is called when production variableNameExpression is exited.
func (s *BaseTemplateParserListener) ExitVariableNameExpression(ctx *VariableNameExpressionContext) {}

// EnterSubTotalCondition is called when production subTotalCondition is entered.
func (s *BaseTemplateParserListener) EnterSubTotalCondition(ctx *SubTotalConditionContext) {}

// ExitSubTotalCondition is called when production subTotalCondition is exited.
func (s *BaseTemplateParserListener) ExitSubTotalCondition(ctx *SubTotalConditionContext) {}

// EnterLookupDataCondition is called when production lookupDataCondition is entered.
func (s *BaseTemplateParserListener) EnterLookupDataCondition(ctx *LookupDataConditionContext) {}

// ExitLookupDataCondition is called when production lookupDataCondition is exited.
func (s *BaseTemplateParserListener) ExitLookupDataCondition(ctx *LookupDataConditionContext) {}

// EnterFilterCondition is called when production filterCondition is entered.
func (s *BaseTemplateParserListener) EnterFilterCondition(ctx *FilterConditionContext) {}

// ExitFilterCondition is called when production filterCondition is exited.
func (s *BaseTemplateParserListener) ExitFilterCondition(ctx *FilterConditionContext) {}

// EnterLookBackCondition is called when production lookBackCondition is entered.
func (s *BaseTemplateParserListener) EnterLookBackCondition(ctx *LookBackConditionContext) {}

// ExitLookBackCondition is called when production lookBackCondition is exited.
func (s *BaseTemplateParserListener) ExitLookBackCondition(ctx *LookBackConditionContext) {}

// EnterDefaultValueCondition is called when production defaultValueCondition is entered.
func (s *BaseTemplateParserListener) EnterDefaultValueCondition(ctx *DefaultValueConditionContext) {}

// ExitDefaultValueCondition is called when production defaultValueCondition is exited.
func (s *BaseTemplateParserListener) ExitDefaultValueCondition(ctx *DefaultValueConditionContext) {}

// EnterDataObject is called when production dataObject is entered.
func (s *BaseTemplateParserListener) EnterDataObject(ctx *DataObjectContext) {}

// ExitDataObject is called when production dataObject is exited.
func (s *BaseTemplateParserListener) ExitDataObject(ctx *DataObjectContext) {}

// EnterDataObjectColumn is called when production dataObjectColumn is entered.
func (s *BaseTemplateParserListener) EnterDataObjectColumn(ctx *DataObjectColumnContext) {}

// ExitDataObjectColumn is called when production dataObjectColumn is exited.
func (s *BaseTemplateParserListener) ExitDataObjectColumn(ctx *DataObjectColumnContext) {}

// EnterSubTotal is called when production subTotal is entered.
func (s *BaseTemplateParserListener) EnterSubTotal(ctx *SubTotalContext) {}

// ExitSubTotal is called when production subTotal is exited.
func (s *BaseTemplateParserListener) ExitSubTotal(ctx *SubTotalContext) {}

// EnterRowsAfter is called when production rowsAfter is entered.
func (s *BaseTemplateParserListener) EnterRowsAfter(ctx *RowsAfterContext) {}

// ExitRowsAfter is called when production rowsAfter is exited.
func (s *BaseTemplateParserListener) ExitRowsAfter(ctx *RowsAfterContext) {}

// EnterFilter is called when production filter is entered.
func (s *BaseTemplateParserListener) EnterFilter(ctx *FilterContext) {}

// ExitFilter is called when production filter is exited.
func (s *BaseTemplateParserListener) ExitFilter(ctx *FilterContext) {}

// EnterFilterValues is called when production filterValues is entered.
func (s *BaseTemplateParserListener) EnterFilterValues(ctx *FilterValuesContext) {}

// ExitFilterValues is called when production filterValues is exited.
func (s *BaseTemplateParserListener) ExitFilterValues(ctx *FilterValuesContext) {}

// EnterFilterCol is called when production filterCol is entered.
func (s *BaseTemplateParserListener) EnterFilterCol(ctx *FilterColContext) {}

// ExitFilterCol is called when production filterCol is exited.
func (s *BaseTemplateParserListener) ExitFilterCol(ctx *FilterColContext) {}

// EnterFilterColValue is called when production filterColValue is entered.
func (s *BaseTemplateParserListener) EnterFilterColValue(ctx *FilterColValueContext) {}

// ExitFilterColValue is called when production filterColValue is exited.
func (s *BaseTemplateParserListener) ExitFilterColValue(ctx *FilterColValueContext) {}

// EnterFilterInColValue is called when production filterInColValue is entered.
func (s *BaseTemplateParserListener) EnterFilterInColValue(ctx *FilterInColValueContext) {}

// ExitFilterInColValue is called when production filterInColValue is exited.
func (s *BaseTemplateParserListener) ExitFilterInColValue(ctx *FilterInColValueContext) {}

// EnterFilterColListValue is called when production filterColListValue is entered.
func (s *BaseTemplateParserListener) EnterFilterColListValue(ctx *FilterColListValueContext) {}

// ExitFilterColListValue is called when production filterColListValue is exited.
func (s *BaseTemplateParserListener) ExitFilterColListValue(ctx *FilterColListValueContext) {}

// EnterLookupData is called when production lookupData is entered.
func (s *BaseTemplateParserListener) EnterLookupData(ctx *LookupDataContext) {}

// ExitLookupData is called when production lookupData is exited.
func (s *BaseTemplateParserListener) ExitLookupData(ctx *LookupDataContext) {}

// EnterLookBack is called when production lookBack is entered.
func (s *BaseTemplateParserListener) EnterLookBack(ctx *LookBackContext) {}

// ExitLookBack is called when production lookBack is exited.
func (s *BaseTemplateParserListener) ExitLookBack(ctx *LookBackContext) {}

// EnterLookupBackValue is called when production lookupBackValue is entered.
func (s *BaseTemplateParserListener) EnterLookupBackValue(ctx *LookupBackValueContext) {}

// ExitLookupBackValue is called when production lookupBackValue is exited.
func (s *BaseTemplateParserListener) ExitLookupBackValue(ctx *LookupBackValueContext) {}

// EnterPickFirst is called when production pickFirst is entered.
func (s *BaseTemplateParserListener) EnterPickFirst(ctx *PickFirstContext) {}

// ExitPickFirst is called when production pickFirst is exited.
func (s *BaseTemplateParserListener) ExitPickFirst(ctx *PickFirstContext) {}

// EnterDefaultValue is called when production defaultValue is entered.
func (s *BaseTemplateParserListener) EnterDefaultValue(ctx *DefaultValueContext) {}

// ExitDefaultValue is called when production defaultValue is exited.
func (s *BaseTemplateParserListener) ExitDefaultValue(ctx *DefaultValueContext) {}
