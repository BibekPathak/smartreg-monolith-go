package variable

import "fmt"

type LiteralType string

const (
	DECIMAL   LiteralType = "DECIMAL"
	NUMBER    LiteralType = "NUMBER"
	STRING    LiteralType = "STRING"
	DATE      LiteralType = "DATE"
	TIMESTAMP LiteralType = "TIMESTAMP"
	BOOLEAN   LiteralType = "BOOLEAN"
)

func (l LiteralType) String() string {
	return fmt.Sprintf("[LiteralType: %s]", string(l))
}

type OperatorType string

const (
	BRACKET  OperatorType = "BRACKET"
	DIVIDE   OperatorType = "DIVIDE"
	MULTIPLY OperatorType = "MULTIPLY"
	PLUS     OperatorType = "PLUS"
	MINUS    OperatorType = "MINUS"
)

func (o OperatorType) String() string {
	switch o {
	case BRACKET:
		return "[OperatorType: ()]"
	case DIVIDE:
		return "[OperatorType: /]"
	case MULTIPLY:
		return "[OperatorType: *]"
	case PLUS:
		return "[OperatorType: +]"
	case MINUS:
		return "[OperatorType: -]"
	default:
		return fmt.Sprintf("[OperatorType: %s]", string(o))
	}
}

type LogicalOperatorType string

const (
	EQUAL_TO     LogicalOperatorType = "EQUAL_TO"
	NOT_EQUAL_TO LogicalOperatorType = "NOT_EQUAL_TO"
	GT           LogicalOperatorType = "GT"
	GTE          LogicalOperatorType = "GTE"
	LT           LogicalOperatorType = "LT"
	LTE          LogicalOperatorType = "LTE"
)

func (l LogicalOperatorType) String() string {
	switch l {
	case EQUAL_TO:
		return "[LogicalOperatorType: ==]"
	case NOT_EQUAL_TO:
		return "[LogicalOperatorType: !=]"
	case GT:
		return "[LogicalOperatorType: >]"
	case GTE:
		return "[LogicalOperatorType: >=]"
	case LT:
		return "[LogicalOperatorType: <]"
	case LTE:
		return "[LogicalOperatorType: <=]"
	default:
		return fmt.Sprintf("[LogicalOperatorType: %s]", string(l))
	}
}

type VariableDataType string

const (
	VARIABLE                  VariableDataType = "VARIABLE"
	VARIABLE_BASELINE         VariableDataType = "VARIABLE_BASELINE"
	VARIABLE_BASELINE_QUARTER VariableDataType = "VARIABLE_BASELINE_QUARTER"
	VARIABLE_BASELINE_YEAR    VariableDataType = "VARIABLE_BASELINE_YEAR"
)

func (v VariableDataType) String() string {
	return fmt.Sprintf("[VariableDataType: %s]", string(v))
}
