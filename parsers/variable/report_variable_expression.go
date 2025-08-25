package variable

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/antlr4-go/antlr/v4"
	"github.com/smarbltech/smartreg-monolith-go/parsers"
	"github.com/smarbltech/smartreg-monolith-go/parsers/antlr/generated/variable"
	"github.com/smarbltech/smartreg-monolith-go/parsers/template"
)

type ReportVariableExpression struct {
	Expression string
	RootNode   ExpressionNode
	Result     *ReportVariableResult
	Exception  error
}

func ParseVariableExpression(expression string) (*ReportVariableExpression, error) {
	parseErrorListener := parsers.NewParseErrorListener()

	input := antlr.NewInputStream(expression)
	lexer := variable.NewVariableLexer(input)
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(parseErrorListener)

	tokens := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := variable.NewVariableParser(tokens)
	parser.RemoveErrorListeners()
	parser.AddErrorListener(parseErrorListener)

	expListener := &ReportVariableExpressionListener{}
	parser.AddParseListener(expListener)
	parser.ReportVariableExpression().EnterRule(expListener)
	if parseErrorListener.HasError() {
		return nil, fmt.Errorf("error parsing report variable expression: %s", parseErrorListener.String())
	}

	rve := expListener.ReportVariableExpression
	rve.Expression = expression
	return rve, nil
}

func (rve *ReportVariableExpression) Evaluate(varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap map[string]any, functionMap map[string]ReportVariableFunction) (*ReportVariableResult, error) {
	if rve.Result == nil {
		result, err := evaluateExpressionNode(rve.RootNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			rve.Exception = err
			return nil, fmt.Errorf("could not evaluate report variable expression: %w", err)
		}
		rve.Result = result
	}
	return rve.Result, nil
}

func evaluateExpressionNode(node ExpressionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap map[string]any, functionMap map[string]ReportVariableFunction) (*ReportVariableResult, error) {
	switch n := node.(type) {
	case *TemplateExpressionNode:
		if val, ok := varMap[n.TemplateExpression.Id]; ok {
			return &ReportVariableResult{Value: val, DataType: getObjectType(val)}, nil
		} else {
			return nil, fmt.Errorf("%s not found in var map", n)
		}
	case *UserInputExpressionNode:
		if val, ok := varMap[n.Id]; ok {
			return &ReportVariableResult{Value: val, DataType: getObjectType(val)}, nil
		} else {
			// FIXME: java scans all the keys, not sure if its needed
			if val, ok = varMap[n.UserInputName]; ok {
				return &ReportVariableResult{Value: val, DataType: getObjectType(val)}, nil
			} else {
				return nil, fmt.Errorf("%s not found in var map while expression evaluation", n)
			}
		}
	case *VariableExpressionNode:
		switch n.VariableExpression.DataType {
		case VARIABLE_BASELINE:
			return getResultFromVarMap(baseLineVarMap, n.VariableExpression)
		case VARIABLE_BASELINE_QUARTER:
			return getResultFromVarMap(baseLineQuarterVarMap, n.VariableExpression)
		case VARIABLE_BASELINE_YEAR:
			return getResultFromVarMap(baseLineYearVarMap, n.VariableExpression)
		default:
			return getResultFromVarMap(varMap, n.VariableExpression)
		}
	case *UnaryOperatorExpressionNode:
		innerRes, err := evaluateExpressionNode(n.InnerExpression, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return nil, fmt.Errorf("could not evaluate inner express while unary operation %s evaluation: %w", n, err)
		}
		switch innerRes.DataType {
		case DECIMAL, NUMBER:
			multiplier := 1
			if n.Operator == MINUS {
				multiplier = -1
			}

			val, err := doArithmeticOperation(MULTIPLY, multiplier, innerRes.Value)
			if err != nil {
				return nil, fmt.Errorf("could not evaluate unary expression: %w", err)
			}
			return &ReportVariableResult{Value: val, DataType: DECIMAL}, nil
		default:
			return nil, fmt.Errorf("unary operation (%s) cannot be done on %s, only %s and %s are allowed", n, innerRes.DataType, DECIMAL, NUMBER)
		}
	case *BracketExpressionNode:
		return evaluateExpressionNode(n.InnerExpression, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
	case *ArithOperatorExpressionNode:
		leftExpressionVal, err := evaluateExpressionNode(n.LeftExpressionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return nil, fmt.Errorf("could not evaluate left expression of arithmetic expression: %w", err)
		}

		rightExpressionval, err := evaluateExpressionNode(n.RightExpressionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return nil, fmt.Errorf("could not evaluate right expression of arithmetic expression: %w", err)
		}

		val, err := doArithmeticOperation(n.Operator, leftExpressionVal.Value, rightExpressionval.Value)
		if err != nil {
			return nil, fmt.Errorf("could not evaluate arithmetic expression: %w", err)
		}
		return &ReportVariableResult{Value: val, DataType: DECIMAL}, nil
	case *ConcatExpressionNode:
		leftExpressionVal, err := evaluateExpressionNode(n.LeftExpression, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return nil, fmt.Errorf("could not evaluate left expression of arithmetic expression: %w", err)
		}

		rightExpressionVal, err := evaluateExpressionNode(n.RightExpression, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return nil, fmt.Errorf("could not evaluate right expression of arithmetic expression: %w", err)
		}

		return &ReportVariableResult{Value: fmt.Sprintf("%s%s", leftExpressionVal.Value, rightExpressionVal.Value), DataType: STRING}, nil
	case *ConditionalExpressionNode:
		ifConditionVal, err := evaluateLogicalCondition(n.LogicalCondition, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return nil, fmt.Errorf("could not evaluate if condition: %w", err)
		}
		if ifConditionVal { // if If condition is true
			ifOutputVal, err := evaluateExpressionNode(n.OutputExpression, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
			if err != nil {
				return nil, fmt.Errorf("could not evaluate if output expression: %w", err)
			}
			return ifOutputVal, nil
		} else if n.ElseConditionNode != nil { // else if is present
			elseIfOutputVal, err := evaluateExpressionNode(n.ElseConditionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
			if err != nil {
				return nil, fmt.Errorf("could not evaluate else if expression: %w", err)
			}
			return elseIfOutputVal, nil
		} else { // else
			elseOutputVal, err := evaluateExpressionNode(n.ElseConditionOutput, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
			if err != nil {
				return nil, fmt.Errorf("could not evaluate else output expression: %w", err)
			}
			return elseOutputVal, nil
		}
	case *FunctionCallExpressionNode:
		function, ok := functionMap[strings.ToLower(n.FunctionName)]
		if !ok {
			return nil, fmt.Errorf("%s not found in active function map", n.FunctionName)
		}

		args := make([]ReportVariableResult, len(n.Arguments))
		for i, argNode := range n.Arguments {
			argExprRes, err := evaluateExpressionNode(argNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
			if err != nil {
				return nil, fmt.Errorf("could not evaluate arg %d of %s function call: %w", i, n.FunctionName, err)
			}
			args[i] = *argExprRes
		}
		functionRes := function.Apply(args)
		return &functionRes, nil
	case *LiteralExpressionNode:
		switch n.LiteralType {
		case STRING:
			return &ReportVariableResult{Value: n.LiteralString, DataType: n.LiteralType}, nil
		case NUMBER:
			bigFloatVal, ok := new(big.Float).SetString(n.LiteralString)
			if !ok {
				return nil, fmt.Errorf("could not convert %s to int", n.LiteralString)
			}
			return &ReportVariableResult{Value: *bigFloatVal, DataType: DECIMAL}, nil
		default:
			bigFloatVal, ok := new(big.Int).SetString(n.LiteralString, 10)
			if !ok {
				return nil, fmt.Errorf("could not convert %s to int", n.LiteralString)
			}
			return &ReportVariableResult{Value: *bigFloatVal, DataType: DECIMAL}, nil
		}
	}

	return nil, fmt.Errorf("invalid node type")
}

func evaluateLogicalCondition(node LogicalConditionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap map[string]any, functionMap map[string]ReportVariableFunction) (bool, error) {
	switch n := node.(type) {
	case *LogicalBracketConditionNode:
		val, err := evaluateLogicalCondition(n.InnerConditionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return false, fmt.Errorf("could not evaluate logical expression inside brackets: %w", err)
		}
		return val, nil
	case *LogicalNotCondtionNode:
		val, err := evaluateLogicalCondition(n.InnerConditionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return false, fmt.Errorf("could not evaluate logical expression for ! operation: %w", err)
		}
		return !val, nil
	case *LogicalAndConditionNode:
		leftVal, err := evaluateLogicalCondition(n.LeftConditionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return false, fmt.Errorf("could not evaluate left logical expression of logical and: %w", err)
		}

		rightVal, err := evaluateLogicalCondition(n.LeftConditionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return false, fmt.Errorf("could not evaluate right logical expression of logical and: %w", err)
		}

		return leftVal && rightVal, nil
	case *LogicalOrConditionNode:
		leftVal, err := evaluateLogicalCondition(n.LeftConditionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return false, fmt.Errorf("could not evaluate left logical expression of logical or: %w", err)
		}

		rightVal, err := evaluateLogicalCondition(n.LeftConditionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return false, fmt.Errorf("could not evaluate right logical expression of logical or: %w", err)
		}

		return leftVal || rightVal, nil
	case *LogicalOperatorConditionNode:
		leftVal, err := evaluateExpressionNode(n.LeftExpressionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return false, fmt.Errorf("could not evaluate left logical expression of logical operation: %w", err)
		}

		rightVal, err := evaluateExpressionNode(n.RightExpressionNode, varMap, baseLineVarMap, baseLineQuarterVarMap, baseLineYearVarMap, functionMap)
		if err != nil {
			return false, fmt.Errorf("could not evaluate right logical expression of logical operation: %w", err)
		}

		return doLogicalOperation(n.Operator, leftVal, rightVal)
	default:
		return false, nil
	}
}

func doLogicalOperation(operation LogicalOperatorType, left, right *ReportVariableResult) (bool, error) {
	if left.DataType == DATETIME && right.DataType == DATETIME {
		leftTime, ok := left.Value.(time.Time)
		if !ok {
			return false, fmt.Errorf("expected datetime for left operand, got - %s", left.Value)
		}

		rightTime, ok := right.Value.(time.Time)
		if !ok {
			return false, fmt.Errorf("expected datetime for right operand, got - %s", right.Value)
		}

		switch operation {
		case EQUAL_TO:
			return leftTime.Equal(rightTime), nil
		case NOT_EQUAL_TO:
			return !leftTime.Equal(rightTime), nil
		case GT:
			return leftTime.After(rightTime), nil
		case GTE:
			return leftTime.After(rightTime) || leftTime.Equal(rightTime), nil
		case LT:
			return leftTime.Before(rightTime), nil
		case LTE:
			return leftTime.Before(rightTime) || leftTime.Equal(rightTime), nil
		default:
			return false, fmt.Errorf("invalid operator type in logical operation for datetime type")
		}
	} else if left.DataType == BOOLEAN && right.DataType == BOOLEAN {
		leftBool, ok := left.Value.(bool)
		if !ok {
			return false, fmt.Errorf("expected boolean for left operand, got - %s", left.Value)
		}

		rightBool, ok := right.Value.(bool)
		if !ok {
			return false, fmt.Errorf("expected boolean for right operand, got - %s", right.Value)
		}

		switch operation {
		case EQUAL_TO:
			return leftBool == rightBool, nil
		case NOT_EQUAL_TO:
			return leftBool != rightBool, nil
		default:
			return false, fmt.Errorf("invalid operator type in logical operation for bool type")
		}
	} else if left.DataType == STRING && right.DataType == STRING {
		leftString, ok := left.Value.(string)
		if !ok {
			return false, fmt.Errorf("expected boolean for left operand, got - %s", left.Value)
		}

		rightString, ok := right.Value.(string)
		if !ok {
			return false, fmt.Errorf("expected boolean for right operand, got - %s", right.Value)
		}

		switch operation {
		case EQUAL_TO:
			return leftString == rightString, nil
		case NOT_EQUAL_TO:
			return leftString != rightString, nil
		default:
			return false, fmt.Errorf("invalid operator type in logical operation for string type")
		}
	} else if (left.DataType == DECIMAL || left.DataType == NUMBER) && (right.DataType == DECIMAL || right.DataType == NUMBER) {
		var leftOperand big.Float
		switch t := left.Value.(type) {
		case big.Float:
			leftOperand = t
		case big.Int:
			leftOperand = *new(big.Float).SetInt(&t)
		case int8, int16, int32, int64, int, uint8, uint16, uint32, uint64, float32, float64:
			convertedVal, ok := new(big.Float).SetString(fmt.Sprintf("%v", t))
			if !ok {
				return false, fmt.Errorf("could not convert left operand to Float")
			}
			leftOperand = *convertedVal
		default:
			return false, fmt.Errorf("left operand %s is not a operand for logical operation", t)
		}

		var rightOperand big.Float
		switch t := right.Value.(type) {
		case big.Float:
			rightOperand = t
		case big.Int:
			rightOperand = *new(big.Float).SetInt(&t)
		case int8, int16, int32, int64, int, uint8, uint16, uint32, uint64, float32, float64:
			convertedVal, ok := new(big.Float).SetString(fmt.Sprintf("%f", t))
			if !ok {
				return false, fmt.Errorf("could not convert right operand - %s to Float", t)
			}
			rightOperand = *convertedVal
		default:
			return false, fmt.Errorf("right operand %s is not a valid arithmetic operand", t)
		}

		switch operation {
		case EQUAL_TO:
			return leftOperand.Cmp(&rightOperand) == 0, nil
		case NOT_EQUAL_TO:
			return leftOperand.Cmp(&rightOperand) != 0, nil
		case GT:
			return leftOperand.Cmp(&rightOperand) > 0, nil
		case GTE:
			return leftOperand.Cmp(&rightOperand) >= 0, nil
		case LT:
			return leftOperand.Cmp(&rightOperand) < 0, nil
		case LTE:
			return leftOperand.Cmp(&rightOperand) <= 0, nil
		default:
			return false, fmt.Errorf("invalid operator type in logical operation for decimal/number type")
		}
	} else {
		return false, fmt.Errorf("invalid type for variable passed in logical operation - %s and %s", left, right)
	}
}

func doArithmeticOperation(operation OperatorType, left, right any) (any, error) {
	var leftOperand big.Float
	switch t := left.(type) {
	case big.Float:
		leftOperand = t
	case big.Int:
		leftOperand = *new(big.Float).SetInt(&t)
	case int8, int16, int32, int64, int, uint8, uint16, uint32, uint64, float32, float64:
		convertedVal, ok := new(big.Float).SetString(fmt.Sprintf("%v", t))
		if !ok {
			return nil, fmt.Errorf("could not convert left operand to Float")
		}
		leftOperand = *convertedVal
	default:
		return nil, fmt.Errorf("left operand %s is not a valid arithmetic operand", left)
	}

	var rightOperand big.Float
	switch t := right.(type) {
	case big.Float:
		rightOperand = t
	case big.Int:
		rightOperand = *new(big.Float).SetInt(&t)
	case int8, int16, int32, int64, int, uint8, uint16, uint32, uint64, float32, float64:
		convertedVal, ok := new(big.Float).SetString(fmt.Sprintf("%v", t))
		if !ok {
			return nil, fmt.Errorf("could not convert right operand - %s to Float", t)
		}
		rightOperand = *convertedVal
	default:
		return nil, fmt.Errorf("right operand %s is not a valid arithmetic operand", right)
	}

	switch operation {
	case PLUS:
		return *(leftOperand.Add(&leftOperand, &rightOperand)), nil
	case MINUS:
		return *(leftOperand.Sub(&leftOperand, &rightOperand)), nil
	case MULTIPLY:
		return *(leftOperand.Mul(&leftOperand, &rightOperand)), nil
	case DIVIDE:
		return *(leftOperand.Quo(&leftOperand, &rightOperand)), nil
	default:
		return nil, fmt.Errorf("invalid arithmetic operation - %s", operation)
	}
}

func getResultFromVarMap(varMap map[string]any, v *VariableExpression) (*ReportVariableResult, error) {
	if val, ok := varMap[v.Id]; ok {
		return &ReportVariableResult{Value: val, DataType: getObjectType(val)}, nil
	} else {
		var varName string
		if v.ReportName != "" {
			varName = fmt.Sprintf("%s.%s", v.ReportName, v.VariableName)
		} else {
			varName = v.VariableName
		}

		// FIXME: java scans all the keys, not sure if its needed
		if val, ok = varMap[varName]; ok {
			return &ReportVariableResult{Value: val, DataType: getObjectType(val)}, nil
		} else {
			return nil, fmt.Errorf("%s not found in var map", varName)
		}
	}
}

func getObjectType(obj any) LiteralType {
	switch obj.(type) {
	case big.Float, float32, float64:
		return DECIMAL
	case big.Int, int32, int64, int, int16, int8, uint32, uint64, uint, uint16, uint8:
		return NUMBER
	case time.Time:
		return DATETIME
	case bool:
		return BOOLEAN
	default:
		return STRING
	}
}

func (rve *ReportVariableExpression) GetAllTemplateExpression() []*template.TemplateExpression {
	templateExpressions := make([]*template.TemplateExpression, 0)
	visitForTemplateExpression(rve.RootNode, &templateExpressions)
	return templateExpressions
}

func visitForTemplateExpression(node ExpressionNode, te *[]*template.TemplateExpression) {
	switch n := node.(type) {
	case *TemplateExpressionNode:
		*te = append(*te, n.TemplateExpression)
		// fmt.Printf("Found template - %s, Template Len - %d\n", n.TemplateExpression.Id, len(te))
	case *UnaryOperatorExpressionNode:
		visitForTemplateExpression(n.InnerExpression, te)
	case *BracketExpressionNode:
		visitForTemplateExpression(n.InnerExpression, te)
	case *ArithOperatorExpressionNode:
		visitForTemplateExpression(n.LeftExpressionNode, te)
		visitForTemplateExpression(n.RightExpressionNode, te)
	case *ConcatExpressionNode:
		visitForTemplateExpression(n.LeftExpression, te)
		visitForTemplateExpression(n.RightExpression, te)
	case *ConditionalExpressionNode:
		visitForTemplateExpressionLogicalCondition(n.LogicalCondition, te)
		visitForTemplateExpression(n.OutputExpression, te)
		if n.ElseConditionNode != nil {
			visitForTemplateExpression(n.ElseConditionNode, te)
		}
		if n.ElseConditionOutput != nil {
			visitForTemplateExpression(n.ElseConditionOutput, te)
		}
	case *FunctionCallExpressionNode:
		for _, arg := range n.Arguments {
			visitForTemplateExpression(arg, te)
		}
	}
}

func visitForTemplateExpressionLogicalCondition(node LogicalConditionNode, te *[]*template.TemplateExpression) {
	switch n := node.(type) {
	case *LogicalBracketConditionNode:
		visitForTemplateExpressionLogicalCondition(n.InnerConditionNode, te)
	case *LogicalNotCondtionNode:
		visitForTemplateExpressionLogicalCondition(n.InnerConditionNode, te)
	case *LogicalAndConditionNode:
		visitForTemplateExpressionLogicalCondition(n.LeftConditionNode, te)
		visitForTemplateExpressionLogicalCondition(n.RightConditionNode, te)
	case *LogicalOrConditionNode:
		visitForTemplateExpressionLogicalCondition(n.LeftConditionNode, te)
		visitForTemplateExpressionLogicalCondition(n.RightConditionNode, te)
	case *LogicalOperatorConditionNode:
		visitForTemplateExpression(n.LeftExpressionNode, te)
		visitForTemplateExpression(n.RightExpressionNode, te)
	}
}
