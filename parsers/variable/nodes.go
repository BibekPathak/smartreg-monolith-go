package variable

import (
	"fmt"

	"github.com/smarbltech/smartreg-monolith-go/parsers/template"
)

// ---------------- Expression Nodes --------------------
type ExpressionNode interface {
	IsExpressionNode()
	fmt.Stringer
}

type ArithOperatorExpressionNode struct {
	Operator            OperatorType
	LeftExpressionNode  ExpressionNode
	RightExpressionNode ExpressionNode
}

func (*ArithOperatorExpressionNode) IsExpressionNode() {}

func (n *ArithOperatorExpressionNode) String() string {
	return fmt.Sprintf("ArithOperatorExpressionNode(%s %s %s)", n.LeftExpressionNode, n.Operator, n.RightExpressionNode)
}

type BracketExpressionNode struct {
	InnerExpression ExpressionNode
}

func (*BracketExpressionNode) IsExpressionNode() {}

func (n *BracketExpressionNode) String() string {
	return fmt.Sprintf("BracketExpressionNode(%s)", n.InnerExpression)
}

type ConcatExpressionNode struct {
	LeftExpression  ExpressionNode
	RightExpression ExpressionNode
}

func (*ConcatExpressionNode) IsExpressionNode() {}

func (n *ConcatExpressionNode) String() string {
	return fmt.Sprintf("ConcatExpressionNode(%s || %s)", n.LeftExpression, n.RightExpression)
}

type ConditionalExpressionNode struct {
	LogicalCondition    LogicalConditionNode
	OutputExpression    ExpressionNode
	ElseConditionNode   *ConditionalExpressionNode
	ElseConditionOutput ExpressionNode
}

func (*ConditionalExpressionNode) IsExpressionNode() {}

func (n *ConditionalExpressionNode) String() string {
	if n.ElseConditionNode != nil {
		return fmt.Sprintf("[ConditionalExpressionNode: if (%s) { %s } else %s]", n.LogicalCondition, n.OutputExpression, n.ElseConditionNode)
	}
	if n.ElseConditionOutput != nil {
		return fmt.Sprintf("[ConditionalExpressionNode: if (%s) { %s } else { %s }]", n.LogicalCondition, n.OutputExpression, n.ElseConditionOutput)
	}
	return fmt.Sprintf("[ConditionalExpressionNode: if (%s) { %s }]", n.LogicalCondition, n.OutputExpression)
}

type FunctionCallExpressionNode struct {
	FunctionName string
	Arguments    []ExpressionNode
}

func (*FunctionCallExpressionNode) IsExpressionNode() {}

func (n *FunctionCallExpressionNode) String() string {
	return fmt.Sprintf("[FunctionCallExpressionNode: %s(%v)]", n.FunctionName, n.Arguments)
}

type LiteralExpressionNode struct {
	LiteralType   LiteralType
	LiteralString string
}

func (*LiteralExpressionNode) IsExpressionNode() {}

func (n *LiteralExpressionNode) String() string {
	return fmt.Sprintf("[LiteralExpressionNode: %s]", n.LiteralString)
}

type TemplateExpressionNode struct {
	TemplateExpression *template.TemplateExpression
}

func (*TemplateExpressionNode) IsExpressionNode() {}

func (n *TemplateExpressionNode) String() string {
	return fmt.Sprintf("[TemplateExpressionNode: %s]", n.TemplateExpression.String())
}

type UnaryOperatorExpressionNode struct {
	Operator        OperatorType
	InnerExpression ExpressionNode
}

func (*UnaryOperatorExpressionNode) IsExpressionNode() {}

func (n *UnaryOperatorExpressionNode) String() string {
	return fmt.Sprintf("[UnaryOperatorExpressionNode: %s%s]", n.Operator, n.InnerExpression)
}

type UserInputExpressionNode struct {
	Id            string
	UserInputName string
}

func (*UserInputExpressionNode) IsExpressionNode() {}

func (n *UserInputExpressionNode) String() string {
	return fmt.Sprintf("[UserInputExpressionNode: ?%s?]", n.UserInputName)
}

type VariableExpressionNode struct {
	VariableExpression *VariableExpression
}

func (*VariableExpressionNode) IsExpressionNode() {}

func (n *VariableExpressionNode) String() string {
	return fmt.Sprintf("[VariableExpressionNode: %s]", n.VariableExpression.String())
}

// ------------- Logical Condition Nodes -------------------
type LogicalConditionNode interface {
	IsLogicalConditionNode()
	fmt.Stringer
}

type LogicalAndConditionNode struct {
	LeftConditionNode  LogicalConditionNode
	RightConditionNode LogicalConditionNode
}

func (*LogicalAndConditionNode) IsLogicalConditionNode() {}

func (n *LogicalAndConditionNode) String() string {
	return fmt.Sprintf("[LogicalAndConditionNode: %s and %s]", n.LeftConditionNode, n.RightConditionNode)
}

type LogicalBracketConditionNode struct {
	InnerConditionNode LogicalConditionNode
}

func (*LogicalBracketConditionNode) IsLogicalConditionNode() {}

func (n *LogicalBracketConditionNode) String() string {
	return fmt.Sprintf("[LogicalBracketConditionNode: (%s)]", n.InnerConditionNode)
}

type LogicalNotCondtionNode struct {
	InnerConditionNode LogicalConditionNode
}

func (*LogicalNotCondtionNode) IsLogicalConditionNode() {}

func (n *LogicalNotCondtionNode) String() string {
	return fmt.Sprintf("[LogicalNotConditionNode: !%s]", n.InnerConditionNode)
}

type LogicalOperatorConditionNode struct {
	Operator            LogicalOperatorType
	LeftExpressionNode  ExpressionNode
	RightExpressionNode ExpressionNode
}

func (*LogicalOperatorConditionNode) IsLogicalConditionNode() {}

func (n *LogicalOperatorConditionNode) String() string {
	return fmt.Sprintf("[LogicalOperatorConditionNode: %s %s %s]", n.LeftExpressionNode, n.Operator, n.RightExpressionNode)
}

type LogicalOrConditionNode struct {
	LeftConditionNode  LogicalConditionNode
	RightConditionNode LogicalConditionNode
}

func (*LogicalOrConditionNode) IsLogicalConditionNode() {}

func (n *LogicalOrConditionNode) String() string {
	return fmt.Sprintf("[LogicalOrConditionNode: %s or %s]", n.LeftConditionNode, n.RightConditionNode)
}
