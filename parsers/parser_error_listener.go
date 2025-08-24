package parsers

import (
	"fmt"
	"strings"

	"github.com/antlr4-go/antlr/v4"
)

type ParseErrorListener struct {
	*antlr.DefaultErrorListener
	errorList []string
}

func NewParseErrorListener() *ParseErrorListener {
	return &ParseErrorListener{
		DefaultErrorListener: &antlr.DefaultErrorListener{},
		errorList:            []string{},
	}
}

// SyntaxError is called by ANTLR on parsing errors
func (l *ParseErrorListener) SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{},
	line, column int, msg string, e antlr.RecognitionException) {

	l.errorList = append(l.errorList, l.getErrorMessage(line, column, msg))
}

func (l *ParseErrorListener) HasError() bool {
	return len(l.errorList) > 0
}

func (l *ParseErrorListener) String() string {
	return "[" + strings.Join(l.errorList, ",") + "]"
}

func (l *ParseErrorListener) getErrorMessage(line, column int, msg string) string {
	return fmt.Sprintf("Error at %d : %d - %s", line, column, msg)
}
