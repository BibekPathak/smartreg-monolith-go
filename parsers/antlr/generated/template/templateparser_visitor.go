// Code generated from TemplateParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package template // TemplateParser
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by TemplateParser.
type TemplateParserVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by TemplateParser#templateExpression.
	VisitTemplateExpression(ctx *TemplateExpressionContext) interface{}

	// Visit a parse tree produced by TemplateParser#variableNameExpression.
	VisitVariableNameExpression(ctx *VariableNameExpressionContext) interface{}

	// Visit a parse tree produced by TemplateParser#subTotalCondition.
	VisitSubTotalCondition(ctx *SubTotalConditionContext) interface{}

	// Visit a parse tree produced by TemplateParser#lookupDataCondition.
	VisitLookupDataCondition(ctx *LookupDataConditionContext) interface{}

	// Visit a parse tree produced by TemplateParser#filterCondition.
	VisitFilterCondition(ctx *FilterConditionContext) interface{}

	// Visit a parse tree produced by TemplateParser#lookBackCondition.
	VisitLookBackCondition(ctx *LookBackConditionContext) interface{}

	// Visit a parse tree produced by TemplateParser#defaultValueCondition.
	VisitDefaultValueCondition(ctx *DefaultValueConditionContext) interface{}

	// Visit a parse tree produced by TemplateParser#dataObject.
	VisitDataObject(ctx *DataObjectContext) interface{}

	// Visit a parse tree produced by TemplateParser#dataObjectColumn.
	VisitDataObjectColumn(ctx *DataObjectColumnContext) interface{}

	// Visit a parse tree produced by TemplateParser#subTotal.
	VisitSubTotal(ctx *SubTotalContext) interface{}

	// Visit a parse tree produced by TemplateParser#rowsAfter.
	VisitRowsAfter(ctx *RowsAfterContext) interface{}

	// Visit a parse tree produced by TemplateParser#filter.
	VisitFilter(ctx *FilterContext) interface{}

	// Visit a parse tree produced by TemplateParser#filterValues.
	VisitFilterValues(ctx *FilterValuesContext) interface{}

	// Visit a parse tree produced by TemplateParser#filterCol.
	VisitFilterCol(ctx *FilterColContext) interface{}

	// Visit a parse tree produced by TemplateParser#filterColValue.
	VisitFilterColValue(ctx *FilterColValueContext) interface{}

	// Visit a parse tree produced by TemplateParser#filterInColValue.
	VisitFilterInColValue(ctx *FilterInColValueContext) interface{}

	// Visit a parse tree produced by TemplateParser#filterColListValue.
	VisitFilterColListValue(ctx *FilterColListValueContext) interface{}

	// Visit a parse tree produced by TemplateParser#lookupData.
	VisitLookupData(ctx *LookupDataContext) interface{}

	// Visit a parse tree produced by TemplateParser#lookBack.
	VisitLookBack(ctx *LookBackContext) interface{}

	// Visit a parse tree produced by TemplateParser#lookupBackValue.
	VisitLookupBackValue(ctx *LookupBackValueContext) interface{}

	// Visit a parse tree produced by TemplateParser#pickFirst.
	VisitPickFirst(ctx *PickFirstContext) interface{}

	// Visit a parse tree produced by TemplateParser#defaultValue.
	VisitDefaultValue(ctx *DefaultValueContext) interface{}
}
