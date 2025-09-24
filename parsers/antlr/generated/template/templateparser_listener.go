// Code generated from TemplateParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package template // TemplateParser
import "github.com/antlr4-go/antlr/v4"

// TemplateParserListener is a complete listener for a parse tree produced by TemplateParser.
type TemplateParserListener interface {
	antlr.ParseTreeListener

	// EnterTemplateExpression is called when entering the templateExpression production.
	EnterTemplateExpression(c *TemplateExpressionContext)

	// EnterVariableNameExpression is called when entering the variableNameExpression production.
	EnterVariableNameExpression(c *VariableNameExpressionContext)

	// EnterSubTotalCondition is called when entering the subTotalCondition production.
	EnterSubTotalCondition(c *SubTotalConditionContext)

	// EnterLookupDataCondition is called when entering the lookupDataCondition production.
	EnterLookupDataCondition(c *LookupDataConditionContext)

	// EnterFilterCondition is called when entering the filterCondition production.
	EnterFilterCondition(c *FilterConditionContext)

	// EnterLookBackCondition is called when entering the lookBackCondition production.
	EnterLookBackCondition(c *LookBackConditionContext)

	// EnterDefaultValueCondition is called when entering the defaultValueCondition production.
	EnterDefaultValueCondition(c *DefaultValueConditionContext)

	// EnterDataObject is called when entering the dataObject production.
	EnterDataObject(c *DataObjectContext)

	// EnterDataObjectColumn is called when entering the dataObjectColumn production.
	EnterDataObjectColumn(c *DataObjectColumnContext)

	// EnterSubTotal is called when entering the subTotal production.
	EnterSubTotal(c *SubTotalContext)

	// EnterRowsAfter is called when entering the rowsAfter production.
	EnterRowsAfter(c *RowsAfterContext)

	// EnterFilter is called when entering the filter production.
	EnterFilter(c *FilterContext)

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

	// EnterLookupData is called when entering the lookupData production.
	EnterLookupData(c *LookupDataContext)

	// EnterLookBack is called when entering the lookBack production.
	EnterLookBack(c *LookBackContext)

	// EnterLookupBackValue is called when entering the lookupBackValue production.
	EnterLookupBackValue(c *LookupBackValueContext)

	// EnterPickFirst is called when entering the pickFirst production.
	EnterPickFirst(c *PickFirstContext)

	// EnterDefaultValue is called when entering the defaultValue production.
	EnterDefaultValue(c *DefaultValueContext)

	// ExitTemplateExpression is called when exiting the templateExpression production.
	ExitTemplateExpression(c *TemplateExpressionContext)

	// ExitVariableNameExpression is called when exiting the variableNameExpression production.
	ExitVariableNameExpression(c *VariableNameExpressionContext)

	// ExitSubTotalCondition is called when exiting the subTotalCondition production.
	ExitSubTotalCondition(c *SubTotalConditionContext)

	// ExitLookupDataCondition is called when exiting the lookupDataCondition production.
	ExitLookupDataCondition(c *LookupDataConditionContext)

	// ExitFilterCondition is called when exiting the filterCondition production.
	ExitFilterCondition(c *FilterConditionContext)

	// ExitLookBackCondition is called when exiting the lookBackCondition production.
	ExitLookBackCondition(c *LookBackConditionContext)

	// ExitDefaultValueCondition is called when exiting the defaultValueCondition production.
	ExitDefaultValueCondition(c *DefaultValueConditionContext)

	// ExitDataObject is called when exiting the dataObject production.
	ExitDataObject(c *DataObjectContext)

	// ExitDataObjectColumn is called when exiting the dataObjectColumn production.
	ExitDataObjectColumn(c *DataObjectColumnContext)

	// ExitSubTotal is called when exiting the subTotal production.
	ExitSubTotal(c *SubTotalContext)

	// ExitRowsAfter is called when exiting the rowsAfter production.
	ExitRowsAfter(c *RowsAfterContext)

	// ExitFilter is called when exiting the filter production.
	ExitFilter(c *FilterContext)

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

	// ExitLookupData is called when exiting the lookupData production.
	ExitLookupData(c *LookupDataContext)

	// ExitLookBack is called when exiting the lookBack production.
	ExitLookBack(c *LookBackContext)

	// ExitLookupBackValue is called when exiting the lookupBackValue production.
	ExitLookupBackValue(c *LookupBackValueContext)

	// ExitPickFirst is called when exiting the pickFirst production.
	ExitPickFirst(c *PickFirstContext)

	// ExitDefaultValue is called when exiting the defaultValue production.
	ExitDefaultValue(c *DefaultValueContext)
}
