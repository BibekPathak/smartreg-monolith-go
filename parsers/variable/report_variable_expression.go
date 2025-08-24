package variable

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"
	"github.com/smarbltech/smartreg-monolith-go/parsers"
	"github.com/smarbltech/smartreg-monolith-go/parsers/antlr/generated/variable"
)

type ReportVariableExpression struct {
	Expression string
	RootNode   ExpressionNode
	Result     ReportVariableResult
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
