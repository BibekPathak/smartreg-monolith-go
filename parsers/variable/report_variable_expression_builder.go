package variable

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/antlr4-go/antlr/v4"
	"github.com/google/uuid"
	"github.com/smarbltech/smartreg-monolith-go/parsers/antlr/generated/variable"
	"github.com/smarbltech/smartreg-monolith-go/parsers/template"
)

type ReportVariableExpressionListener struct {
	variable.BaseVariableParserListener
	ReportVariableExpression *ReportVariableExpression
}

func (l *ReportVariableExpressionListener) ExitReportVariableExpression(ctx *variable.ReportVariableExpressionContext) {
	rootNode, err := parseExpressionNode(ctx.Expression())
	if err != nil {
		fmt.Printf("could not parse expression: %s", err)
	}

	// TODO: add the err to the object
	l.ReportVariableExpression = &ReportVariableExpression{
		RootNode: rootNode,
	}
}

func getOperator(token antlr.Token) OperatorType {
	switch token.GetText() {
	case "+":
		return PLUS
	case "-":
		return MINUS
	case "*":
		return MULTIPLY
	case "/":
		return DIVIDE
	default:
		return PLUS
	}
}

func getLogicalOperator(token antlr.Token) LogicalOperatorType {
	switch token.GetText() {
	case "==":
		return EQUAL_TO
	case "!=":
		return NOT_EQUAL_TO
	case ">":
		return GT
	case ">=":
		return GTE
	case "<":
		return LT
	case "<=":
		return LTE
	default:
		return EQUAL_TO
	}
}

func parseExpressionNode(ctx variable.IExpressionContext) (ExpressionNode, error) {
	switch exp := ctx.(type) {
	case *variable.SimpleExpressionContext:
		return parseValueExpression(exp.ValueExpression())
	case *variable.UnaryExpressionContext:
		n := &UnaryOperatorExpressionNode{}

		if exp.PLUS() != nil {
			n.Operator = PLUS
		} else {
			n.Operator = MINUS
		}

		innerExpression, err := parseValueExpression(exp.ValueExpression())
		if err != nil {
			return nil, fmt.Errorf("could not parse unary expression: %w", err)
		}
		n.InnerExpression = innerExpression
		return n, nil
	case *variable.BracketExpressionContext:
		n := &BracketExpressionNode{}
		innerExpression, err := parseExpressionNode(exp.Expression())
		if err != nil {
			return nil, fmt.Errorf("could not parse bracket expression: %w", err)
		}
		n.InnerExpression = innerExpression
		return n, nil
	case *variable.ArithDivideExpressionContext:
		n := &ArithOperatorExpressionNode{
			Operator: getOperator(exp.GetOperator()),
		}

		leftExpression, err := parseExpressionNode(exp.GetLeft())
		if err != nil {
			return nil, fmt.Errorf("could not parse left expression: %w", err)
		}
		n.LeftExpressionNode = leftExpression

		rightExpression, err := parseExpressionNode(exp.GetRight())
		if err != nil {
			return nil, fmt.Errorf("could not parse right expression: %w", err)
		}
		n.RightExpressionNode = rightExpression

		return n, nil

	case *variable.ArithMultiplyExpressionContext:
		n := &ArithOperatorExpressionNode{
			Operator: getOperator(exp.GetOperator()),
		}

		leftExpression, err := parseExpressionNode(exp.GetLeft())
		if err != nil {
			return nil, fmt.Errorf("could not parse left expression: %w", err)
		}
		n.LeftExpressionNode = leftExpression

		rightExpression, err := parseExpressionNode(exp.GetRight())
		if err != nil {
			return nil, fmt.Errorf("could not parse right expression: %w", err)
		}
		n.RightExpressionNode = rightExpression

		return n, nil
	case *variable.ArithAddExpressionContext:
		n := &ArithOperatorExpressionNode{
			Operator: getOperator(exp.GetOperator()),
		}

		leftExpression, err := parseExpressionNode(exp.GetLeft())
		if err != nil {
			return nil, fmt.Errorf("could not parse left expression: %w", err)
		}
		n.LeftExpressionNode = leftExpression

		rightExpression, err := parseExpressionNode(exp.GetRight())
		if err != nil {
			return nil, fmt.Errorf("could not parse right expression: %w", err)
		}
		n.RightExpressionNode = rightExpression

		return n, nil
	case *variable.ArithSubExpressionContext:
		n := &ArithOperatorExpressionNode{
			Operator: getOperator(exp.GetOperator()),
		}

		leftExpression, err := parseExpressionNode(exp.GetLeft())
		if err != nil {
			return nil, fmt.Errorf("could not parse left expression: %w", err)
		}
		n.LeftExpressionNode = leftExpression

		rightExpression, err := parseExpressionNode(exp.GetRight())
		if err != nil {
			return nil, fmt.Errorf("could not parse right expression: %w", err)
		}
		n.RightExpressionNode = rightExpression

		return n, nil
	case *variable.FunctionCallExpressionContext:
		n := &FunctionCallExpressionNode{
			FunctionName: exp.GetFunctionName().GetText(),
		}

		args := make([]ExpressionNode, len(exp.GetArgument()))
		for i, arg := range exp.GetArgument() {
			val, err := parseExpressionNode(arg)
			if err != nil {
				return nil, fmt.Errorf("could not parse argument %d of function call: %w", i, err)
			}
			args[i] = val
		}
		n.Arguments = args

		return n, nil
	case *variable.ConcatValueExpressionContext:
		n := &ConcatExpressionNode{}

		leftExpression, err := parseExpressionNode(exp.GetLeft())
		if err != nil {
			return nil, fmt.Errorf("could not parse left expression of concat: %w", err)
		}
		n.LeftExpression = leftExpression

		rightExpression, err := parseExpressionNode(exp.GetRight())
		if err != nil {
			return nil, fmt.Errorf("could not parse right expression of concat: %w", err)
		}
		n.RightExpression = rightExpression

		return n, nil
	case *variable.ConditionalValueExpressionContext:
		return parseConditionalExpression(exp.ConditionalExpression())
	default:
		return nil, fmt.Errorf("invalid expression type")
	}
}

func parseConditionalExpression(ctx variable.IConditionalExpressionContext) (*ConditionalExpressionNode, error) {
	n := &ConditionalExpressionNode{}

	logicalCondition, err := parseLogicalExpression(ctx.IfExpression().GetLogicalCond())
	if err != nil {
		return nil, fmt.Errorf("could not parse logical expression: %w", err)
	}
	n.LogicalCondition = logicalCondition

	outputExpression, err := parseExpressionNode(ctx.IfExpression().GetOutput())
	if err != nil {
		return nil, fmt.Errorf("could not parse if condition's output expression: %w", err)
	}
	n.OutputExpression = outputExpression

	if ctx.ElseExpression() != nil {
		if ctx.ElseExpression().ConditionalExpression() != nil {
			elseConditionNode, err := parseConditionalExpression(ctx.ElseExpression().ConditionalExpression())
			if err != nil {
				return nil, fmt.Errorf("could not parse else condition: %w", err)
			}
			n.ElseConditionNode = elseConditionNode
		} else {
			elseConditionOuput, err := parseExpressionNode(ctx.ElseExpression().GetOutput())
			if err != nil {
				return nil, fmt.Errorf("could not parse else condition: %w", err)
			}
			n.ElseConditionOutput = elseConditionOuput
		}
	}

	return n, nil
}

func parseLogicalExpression(ctx variable.ILogicalExpressionContext) (LogicalConditionNode, error) {
	switch l := ctx.(type) {
	case *variable.LogicalBracketExpressionContext:
		n := &LogicalBracketConditionNode{}
		innerCondition, err := parseLogicalExpression(l.LogicalExpression())
		if err != nil {
			return nil, fmt.Errorf("could not parse logical bracket condition: %w", err)
		}
		n.InnerConditionNode = innerCondition

		return n, nil
	case *variable.LogicalNotExpressionContext:
		n := &LogicalNotCondtionNode{}
		innerCondition, err := parseLogicalExpression(l.LogicalExpression())
		if err != nil {
			return nil, fmt.Errorf("could not parse logical not condition: %w", err)
		}
		n.InnerConditionNode = innerCondition

		return n, nil
	case *variable.LogicalAndExpressionContext:
		n := &LogicalAndConditionNode{}

		leftExpression, err := parseLogicalExpression(l.GetLeft())
		if err != nil {
			return nil, fmt.Errorf("could not parse left expression of logical and: %w", err)
		}
		n.LeftConditionNode = leftExpression

		rightExpression, err := parseLogicalExpression(l.GetRight())
		if err != nil {
			return nil, fmt.Errorf("could not parse right expression of logical and: %w", err)
		}
		n.RightConditionNode = rightExpression

		return n, nil
	case *variable.LogicalOrExpressionContext:
		n := &LogicalOrConditionNode{}

		leftExpression, err := parseLogicalExpression(l.GetLeft())
		if err != nil {
			return nil, fmt.Errorf("could not parse left expression of logical or: %w", err)
		}
		n.LeftConditionNode = leftExpression

		rightExpression, err := parseLogicalExpression(l.GetRight())
		if err != nil {
			return nil, fmt.Errorf("could not parse right expression of logical or: %w", err)
		}
		n.RightConditionNode = rightExpression

		return n, nil
	case *variable.LogicalCompExpressionContext:
		n := &LogicalOperatorConditionNode{}
		n.Operator = getLogicalOperator(l.GetLogicalOp())

		leftExpression, err := parseExpressionNode(l.GetLeft())
		if err != nil {
			return nil, fmt.Errorf("could not parse left expression of logical comp: %w", err)
		}
		n.LeftExpressionNode = leftExpression

		rightExpression, err := parseExpressionNode(l.GetRight())
		if err != nil {
			return nil, fmt.Errorf("could not parse right expression of conlogical compcat: %w", err)
		}
		n.RightExpressionNode = rightExpression

		return n, nil
	}
	return nil, nil
}

func parseValueExpression(ctx variable.IValueExpressionContext) (ExpressionNode, error) {
	if ctx.TemplateExpression() != nil {
		n := &TemplateExpressionNode{}
		te, err := parseTemplateExpression(ctx.TemplateExpression())
		if err != nil {
			return nil, fmt.Errorf("could not parse value expression: %w", err)
		}
		n.TemplateExpression = te
		return n, nil
	} else if ctx.VariableNameExpression() != nil {
		n := &VariableExpressionNode{}
		ve := &VariableExpression{
			Id:           uuid.NewString(),
			VariableName: ctx.VariableNameExpression().GetVarName().GetText(),
		}

		if ctx.VariableNameExpression().GetReportName() != nil {
			ve.ReportName = ctx.VariableNameExpression().GetReportName().GetText()
		}

		if ctx.VariableNameExpression().AT_HASH() != nil {
			ve.DataType = VARIABLE_BASELINE
		} else if ctx.VariableNameExpression().AT_QUARTER() != nil {
			ve.DataType = VARIABLE_BASELINE_QUARTER
		} else if ctx.VariableNameExpression().AT_YEAR() != nil {
			ve.DataType = VARIABLE_BASELINE_YEAR
		} else {
			ve.DataType = VARIABLE
		}

		n.VariableExpression = ve
		return n, nil
	} else if ctx.UserInputExpression() != nil {
		n := &UserInputExpressionNode{
			Id:            uuid.NewString(),
			UserInputName: ctx.UserInputExpression().GetUserInputName().GetText(),
		}
		return n, nil
	} else {
		n := &LiteralExpressionNode{}

		if ctx.LiteralExpression() != nil {
			if ctx.LiteralExpression().DECIMAL_VALUE() != nil {
				n.LiteralType = DECIMAL
				n.LiteralString = ctx.LiteralExpression().GetText()
			} else if ctx.LiteralExpression().NUMBER() != nil {
				n.LiteralType = NUMBER
				n.LiteralString = ctx.LiteralExpression().GetText()
			} else {
				n.LiteralType = STRING
				trimmedString := strings.TrimSpace(ctx.LiteralExpression().GetText())
				n.LiteralString = trimmedString[1 : len(trimmedString)-2]
			}
		}

		return n, nil
	}
}

func parseTemplateExpression(ctx variable.ITemplateExpressionContext) (*template.TemplateExpression, error) {
	te := &template.TemplateExpression{
		Id: uuid.NewString(),
	}

	if ctx.DataObject() != nil {
		te.DataObject = ctx.DataObject().GetText()
	}
	if ctx.DataObjectColumn() != nil {
		te.DataObjectColumn = ctx.DataObjectColumn().GetText()
	}

	if ctx.PickFirst() != nil {
		te.PickFirstValue = true
		if ctx.DefaultValue() != nil {
			te.DefaultValue = parseDefaultValueContext(ctx.DefaultValue())
		}
	} else if ctx.TemplateCondition() != nil {
		err := parseTemplateConditions(te, ctx.TemplateCondition())
		if err != nil {
			return nil, fmt.Errorf("could not parse template condition: %w", err)
		}
	}

	if ctx.HASH() != nil {
		te.TemplateDataType = template.BASELINE
		o := 1
		te.LookBackPeriod = &o
	} else if ctx.HASH_QUARTER() != nil {
		te.TemplateDataType = template.BASELINE_QUARTER
		if te.LookBackPeriod == nil {
			o := 1
			te.LookBackPeriod = &o
		}
	} else if ctx.HASH_YEAR() != nil {
		te.TemplateDataType = template.BASELINE_YEAR
		if te.LookBackPeriod == nil {
			o := 1
			te.LookBackPeriod = &o
		}
	} else {
		if te.LookBackPeriod == nil {
			te.TemplateDataType = template.CURRENT
		} else if te.TemplateDataType == "" {
			te.TemplateDataType = template.BASELINE
		}
	}

	return te, nil
}

func parseTemplateConditions(te *template.TemplateExpression, ctx variable.ITemplateConditionContext) error {
	switch t := ctx.(type) {
	case *variable.LookupDataConditionContext:
		te.LookupData = true
		te.TemplateFilterList = parseFilterValuesContext(t.LookupData().GetFilterList())

	case *variable.LookBackConditionContext:
		te.LookupData = true
		val, err := strconv.Atoi(t.LookBack().LookupBackValue().GetText())
		if err != nil {
			return fmt.Errorf("lookback value not a valid number: %w", err)
		}
		te.LookBackPeriod = &val
	case *variable.DefaultValueConditionContext:
		te.DefaultValue = parseDefaultValueContext(t.DefaultValue())
	}

	return nil
}

func parseFilterValuesContext(filterList []variable.IFilterValuesContext) []*template.TemplateFilter {
	tfList := make([]*template.TemplateFilter, 0)
	for _, f := range filterList {
		tf := &template.TemplateFilter{
			Key: f.FilterCol().GetText(),
		}

		if f.FilterInColValue() != nil {
			if f.NOT() != nil {
				tf.Operation = template.NOT_IN
			} else {
				tf.Operation = template.IN
			}

			valueList := make([]string, len(f.FilterInColValue().GetFilterValueList()))
			for i, s := range f.FilterInColValue().GetFilterValueList() {
				valueList[i] = s.STRING().GetText()[1 : len(s.STRING().GetText())-2]
			}
			tf.ValueList = valueList
		} else {
			tf.Value = f.FilterColValue().GetText()[1:]

			if f.NOT_EQUAL() != nil {
				tf.Operation = template.NOT_EQUAL
			} else {
				tf.Operation = template.EQUAL
			}
		}
		tfList = append(tfList, tf)
	}

	return tfList
}

func parseDefaultValueContext(ctx variable.IDefaultValueContext) *template.TemplateDefaultValue {
	dv := &template.TemplateDefaultValue{}

	valString := strings.TrimSpace(ctx.GetValue().GetText())
	dv.DefaultValue = valString[1 : len(valString)-2]
	if strings.EqualFold(ctx.GetDataType().GetText(), "int") {
		dv.DataType = template.INTEGER
	} else if strings.EqualFold(ctx.GetDataType().GetText(), "decimal") {
		dv.DataType = template.DECIMAL
	} else {
		dv.DataType = template.STRING
	}

	return dv
}
