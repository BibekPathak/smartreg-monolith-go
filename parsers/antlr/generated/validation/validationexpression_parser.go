// Code generated from ValidationExpressionParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package validation // ValidationExpressionParser
import (
	"fmt"
	"strconv"
	"sync"

	"github.com/antlr4-go/antlr/v4"
)

// Suppress unused import errors
var _ = fmt.Printf
var _ = strconv.Itoa
var _ = sync.Once{}

type ValidationExpressionParser struct {
	*antlr.BaseParser
}

var ValidationExpressionParserParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func validationexpressionparserParserInit() {
	staticData := &ValidationExpressionParserParserStaticData
	staticData.LiteralNames = []string{
		"", "'('", "')'", "','", "'.'", "'+'", "'-'", "'*'", "'/'", "'='", "'!='",
		"'>'", "'<'", "'>='", "'<='", "'=='", "'STRING'", "'INTEGER'", "'BOOLEAN'",
		"'DATE'", "'DOUBLE'", "'LONG'", "'CHECK_TYPE'", "'THRESHOLD'", "'AND'",
		"'OR'", "'@@'",
	}
	staticData.SymbolicNames = []string{
		"", "LPAREN", "RPAREN", "COMMA", "DOT", "PLUS", "MINUS", "MULTIPLY",
		"DIVIDE", "EQ", "NEQ", "GT", "LT", "GTE", "LTE", "EQUAL_TO", "STRING_TYPE",
		"INTEGER_TYPE", "BOOLEAN_TYPE", "DATE_TYPE", "DOUBLE_TYPE", "LONG_TYPE",
		"CHECK_TYPE", "THRESHOLD", "AND", "OR", "AT_AT", "IDENTIFIER", "NUMBER",
		"STRING", "WS", "LINE_COMMENT", "COMMENT",
	}
	staticData.RuleNames = []string{
		"validationExpression", "booleanExpression", "comparisonExpression",
		"arithmeticExpression", "comparisonOperator", "valueExpression", "literalExpression",
		"variableNameExpression", "logicalOperator", "functionCall", "dataType",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 1, 32, 106, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2, 4, 7,
		4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2, 10, 7,
		10, 1, 0, 1, 0, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 3, 1, 33,
		8, 1, 1, 1, 1, 1, 1, 1, 1, 1, 5, 1, 39, 8, 1, 10, 1, 12, 1, 42, 9, 1, 1,
		2, 1, 2, 1, 2, 1, 2, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 3, 3, 54, 8, 3,
		1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3,
		5, 3, 68, 8, 3, 10, 3, 12, 3, 71, 9, 3, 1, 4, 1, 4, 1, 5, 1, 5, 3, 5, 77,
		8, 5, 1, 6, 1, 6, 1, 7, 1, 7, 1, 7, 1, 7, 1, 7, 1, 8, 1, 8, 1, 9, 1, 9,
		1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9, 1, 9,
		3, 9, 102, 8, 9, 1, 10, 1, 10, 1, 10, 0, 2, 2, 6, 11, 0, 2, 4, 6, 8, 10,
		12, 14, 16, 18, 20, 0, 4, 1, 0, 9, 14, 1, 0, 28, 29, 1, 0, 24, 25, 1, 0,
		16, 21, 104, 0, 22, 1, 0, 0, 0, 2, 32, 1, 0, 0, 0, 4, 43, 1, 0, 0, 0, 6,
		53, 1, 0, 0, 0, 8, 72, 1, 0, 0, 0, 10, 76, 1, 0, 0, 0, 12, 78, 1, 0, 0,
		0, 14, 80, 1, 0, 0, 0, 16, 85, 1, 0, 0, 0, 18, 101, 1, 0, 0, 0, 20, 103,
		1, 0, 0, 0, 22, 23, 3, 2, 1, 0, 23, 24, 5, 0, 0, 1, 24, 1, 1, 0, 0, 0,
		25, 26, 6, 1, -1, 0, 26, 33, 3, 4, 2, 0, 27, 33, 3, 18, 9, 0, 28, 29, 5,
		1, 0, 0, 29, 30, 3, 2, 1, 0, 30, 31, 5, 2, 0, 0, 31, 33, 1, 0, 0, 0, 32,
		25, 1, 0, 0, 0, 32, 27, 1, 0, 0, 0, 32, 28, 1, 0, 0, 0, 33, 40, 1, 0, 0,
		0, 34, 35, 10, 1, 0, 0, 35, 36, 3, 16, 8, 0, 36, 37, 3, 2, 1, 2, 37, 39,
		1, 0, 0, 0, 38, 34, 1, 0, 0, 0, 39, 42, 1, 0, 0, 0, 40, 38, 1, 0, 0, 0,
		40, 41, 1, 0, 0, 0, 41, 3, 1, 0, 0, 0, 42, 40, 1, 0, 0, 0, 43, 44, 3, 6,
		3, 0, 44, 45, 3, 8, 4, 0, 45, 46, 3, 6, 3, 0, 46, 5, 1, 0, 0, 0, 47, 48,
		6, 3, -1, 0, 48, 54, 3, 10, 5, 0, 49, 50, 5, 1, 0, 0, 50, 51, 3, 6, 3,
		0, 51, 52, 5, 2, 0, 0, 52, 54, 1, 0, 0, 0, 53, 47, 1, 0, 0, 0, 53, 49,
		1, 0, 0, 0, 54, 69, 1, 0, 0, 0, 55, 56, 10, 4, 0, 0, 56, 57, 5, 8, 0, 0,
		57, 68, 3, 6, 3, 5, 58, 59, 10, 3, 0, 0, 59, 60, 5, 7, 0, 0, 60, 68, 3,
		6, 3, 4, 61, 62, 10, 2, 0, 0, 62, 63, 5, 5, 0, 0, 63, 68, 3, 6, 3, 3, 64,
		65, 10, 1, 0, 0, 65, 66, 5, 6, 0, 0, 66, 68, 3, 6, 3, 2, 67, 55, 1, 0,
		0, 0, 67, 58, 1, 0, 0, 0, 67, 61, 1, 0, 0, 0, 67, 64, 1, 0, 0, 0, 68, 71,
		1, 0, 0, 0, 69, 67, 1, 0, 0, 0, 69, 70, 1, 0, 0, 0, 70, 7, 1, 0, 0, 0,
		71, 69, 1, 0, 0, 0, 72, 73, 7, 0, 0, 0, 73, 9, 1, 0, 0, 0, 74, 77, 3, 14,
		7, 0, 75, 77, 3, 12, 6, 0, 76, 74, 1, 0, 0, 0, 76, 75, 1, 0, 0, 0, 77,
		11, 1, 0, 0, 0, 78, 79, 7, 1, 0, 0, 79, 13, 1, 0, 0, 0, 80, 81, 5, 26,
		0, 0, 81, 82, 5, 27, 0, 0, 82, 83, 5, 4, 0, 0, 83, 84, 5, 27, 0, 0, 84,
		15, 1, 0, 0, 0, 85, 86, 7, 2, 0, 0, 86, 17, 1, 0, 0, 0, 87, 88, 5, 22,
		0, 0, 88, 89, 5, 1, 0, 0, 89, 90, 3, 14, 7, 0, 90, 91, 5, 3, 0, 0, 91,
		92, 3, 20, 10, 0, 92, 93, 5, 2, 0, 0, 93, 102, 1, 0, 0, 0, 94, 95, 5, 23,
		0, 0, 95, 96, 5, 1, 0, 0, 96, 97, 3, 6, 3, 0, 97, 98, 5, 3, 0, 0, 98, 99,
		3, 6, 3, 0, 99, 100, 5, 2, 0, 0, 100, 102, 1, 0, 0, 0, 101, 87, 1, 0, 0,
		0, 101, 94, 1, 0, 0, 0, 102, 19, 1, 0, 0, 0, 103, 104, 7, 3, 0, 0, 104,
		21, 1, 0, 0, 0, 7, 32, 40, 53, 67, 69, 76, 101,
	}
	deserializer := antlr.NewATNDeserializer(nil)
	staticData.atn = deserializer.Deserialize(staticData.serializedATN)
	atn := staticData.atn
	staticData.decisionToDFA = make([]*antlr.DFA, len(atn.DecisionToState))
	decisionToDFA := staticData.decisionToDFA
	for index, state := range atn.DecisionToState {
		decisionToDFA[index] = antlr.NewDFA(state, index)
	}
}

// ValidationExpressionParserInit initializes any static state used to implement ValidationExpressionParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewValidationExpressionParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func ValidationExpressionParserInit() {
	staticData := &ValidationExpressionParserParserStaticData
	staticData.once.Do(validationexpressionparserParserInit)
}

// NewValidationExpressionParser produces a new parser instance for the optional input antlr.TokenStream.
func NewValidationExpressionParser(input antlr.TokenStream) *ValidationExpressionParser {
	ValidationExpressionParserInit()
	this := new(ValidationExpressionParser)
	this.BaseParser = antlr.NewBaseParser(input)
	staticData := &ValidationExpressionParserParserStaticData
	this.Interpreter = antlr.NewParserATNSimulator(this, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	this.RuleNames = staticData.RuleNames
	this.LiteralNames = staticData.LiteralNames
	this.SymbolicNames = staticData.SymbolicNames
	this.GrammarFileName = "ValidationExpressionParser.g4"

	return this
}

// ValidationExpressionParser tokens.
const (
	ValidationExpressionParserEOF          = antlr.TokenEOF
	ValidationExpressionParserLPAREN       = 1
	ValidationExpressionParserRPAREN       = 2
	ValidationExpressionParserCOMMA        = 3
	ValidationExpressionParserDOT          = 4
	ValidationExpressionParserPLUS         = 5
	ValidationExpressionParserMINUS        = 6
	ValidationExpressionParserMULTIPLY     = 7
	ValidationExpressionParserDIVIDE       = 8
	ValidationExpressionParserEQ           = 9
	ValidationExpressionParserNEQ          = 10
	ValidationExpressionParserGT           = 11
	ValidationExpressionParserLT           = 12
	ValidationExpressionParserGTE          = 13
	ValidationExpressionParserLTE          = 14
	ValidationExpressionParserEQUAL_TO     = 15
	ValidationExpressionParserSTRING_TYPE  = 16
	ValidationExpressionParserINTEGER_TYPE = 17
	ValidationExpressionParserBOOLEAN_TYPE = 18
	ValidationExpressionParserDATE_TYPE    = 19
	ValidationExpressionParserDOUBLE_TYPE  = 20
	ValidationExpressionParserLONG_TYPE    = 21
	ValidationExpressionParserCHECK_TYPE   = 22
	ValidationExpressionParserTHRESHOLD    = 23
	ValidationExpressionParserAND          = 24
	ValidationExpressionParserOR           = 25
	ValidationExpressionParserAT_AT        = 26
	ValidationExpressionParserIDENTIFIER   = 27
	ValidationExpressionParserNUMBER       = 28
	ValidationExpressionParserSTRING       = 29
	ValidationExpressionParserWS           = 30
	ValidationExpressionParserLINE_COMMENT = 31
	ValidationExpressionParserCOMMENT      = 32
)

// ValidationExpressionParser rules.
const (
	ValidationExpressionParserRULE_validationExpression   = 0
	ValidationExpressionParserRULE_booleanExpression      = 1
	ValidationExpressionParserRULE_comparisonExpression   = 2
	ValidationExpressionParserRULE_arithmeticExpression   = 3
	ValidationExpressionParserRULE_comparisonOperator     = 4
	ValidationExpressionParserRULE_valueExpression        = 5
	ValidationExpressionParserRULE_literalExpression      = 6
	ValidationExpressionParserRULE_variableNameExpression = 7
	ValidationExpressionParserRULE_logicalOperator        = 8
	ValidationExpressionParserRULE_functionCall           = 9
	ValidationExpressionParserRULE_dataType               = 10
)

// IValidationExpressionContext is an interface to support dynamic dispatch.
type IValidationExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	BooleanExpression() IBooleanExpressionContext
	EOF() antlr.TerminalNode

	// IsValidationExpressionContext differentiates from other interfaces.
	IsValidationExpressionContext()
}

type ValidationExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyValidationExpressionContext() *ValidationExpressionContext {
	var p = new(ValidationExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_validationExpression
	return p
}

func InitEmptyValidationExpressionContext(p *ValidationExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_validationExpression
}

func (*ValidationExpressionContext) IsValidationExpressionContext() {}

func NewValidationExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ValidationExpressionContext {
	var p = new(ValidationExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_validationExpression

	return p
}

func (s *ValidationExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ValidationExpressionContext) BooleanExpression() IBooleanExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBooleanExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBooleanExpressionContext)
}

func (s *ValidationExpressionContext) EOF() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserEOF, 0)
}

func (s *ValidationExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ValidationExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ValidationExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterValidationExpression(s)
	}
}

func (s *ValidationExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitValidationExpression(s)
	}
}

func (s *ValidationExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitValidationExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) ValidationExpression() (localctx IValidationExpressionContext) {
	localctx = NewValidationExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 0, ValidationExpressionParserRULE_validationExpression)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(22)
		p.booleanExpression(0)
	}
	{
		p.SetState(23)
		p.Match(ValidationExpressionParserEOF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IBooleanExpressionContext is an interface to support dynamic dispatch.
type IBooleanExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsBooleanExpressionContext differentiates from other interfaces.
	IsBooleanExpressionContext()
}

type BooleanExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyBooleanExpressionContext() *BooleanExpressionContext {
	var p = new(BooleanExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_booleanExpression
	return p
}

func InitEmptyBooleanExpressionContext(p *BooleanExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_booleanExpression
}

func (*BooleanExpressionContext) IsBooleanExpressionContext() {}

func NewBooleanExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *BooleanExpressionContext {
	var p = new(BooleanExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_booleanExpression

	return p
}

func (s *BooleanExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *BooleanExpressionContext) CopyAll(ctx *BooleanExpressionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *BooleanExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BooleanExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type ParenBooleanExpressionContext struct {
	BooleanExpressionContext
}

func NewParenBooleanExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ParenBooleanExpressionContext {
	var p = new(ParenBooleanExpressionContext)

	InitEmptyBooleanExpressionContext(&p.BooleanExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*BooleanExpressionContext))

	return p
}

func (s *ParenBooleanExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ParenBooleanExpressionContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserLPAREN, 0)
}

func (s *ParenBooleanExpressionContext) BooleanExpression() IBooleanExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBooleanExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBooleanExpressionContext)
}

func (s *ParenBooleanExpressionContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserRPAREN, 0)
}

func (s *ParenBooleanExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterParenBooleanExpression(s)
	}
}

func (s *ParenBooleanExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitParenBooleanExpression(s)
	}
}

func (s *ParenBooleanExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitParenBooleanExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type ComparisonBooleanExpressionContext struct {
	BooleanExpressionContext
}

func NewComparisonBooleanExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ComparisonBooleanExpressionContext {
	var p = new(ComparisonBooleanExpressionContext)

	InitEmptyBooleanExpressionContext(&p.BooleanExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*BooleanExpressionContext))

	return p
}

func (s *ComparisonBooleanExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ComparisonBooleanExpressionContext) ComparisonExpression() IComparisonExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonExpressionContext)
}

func (s *ComparisonBooleanExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterComparisonBooleanExpression(s)
	}
}

func (s *ComparisonBooleanExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitComparisonBooleanExpression(s)
	}
}

func (s *ComparisonBooleanExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitComparisonBooleanExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type LogicalExpressionContext struct {
	BooleanExpressionContext
	left  IBooleanExpressionContext
	right IBooleanExpressionContext
}

func NewLogicalExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LogicalExpressionContext {
	var p = new(LogicalExpressionContext)

	InitEmptyBooleanExpressionContext(&p.BooleanExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*BooleanExpressionContext))

	return p
}

func (s *LogicalExpressionContext) GetLeft() IBooleanExpressionContext { return s.left }

func (s *LogicalExpressionContext) GetRight() IBooleanExpressionContext { return s.right }

func (s *LogicalExpressionContext) SetLeft(v IBooleanExpressionContext) { s.left = v }

func (s *LogicalExpressionContext) SetRight(v IBooleanExpressionContext) { s.right = v }

func (s *LogicalExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalExpressionContext) LogicalOperator() ILogicalOperatorContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILogicalOperatorContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILogicalOperatorContext)
}

func (s *LogicalExpressionContext) AllBooleanExpression() []IBooleanExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IBooleanExpressionContext); ok {
			len++
		}
	}

	tst := make([]IBooleanExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IBooleanExpressionContext); ok {
			tst[i] = t.(IBooleanExpressionContext)
			i++
		}
	}

	return tst
}

func (s *LogicalExpressionContext) BooleanExpression(i int) IBooleanExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBooleanExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBooleanExpressionContext)
}

func (s *LogicalExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterLogicalExpression(s)
	}
}

func (s *LogicalExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitLogicalExpression(s)
	}
}

func (s *LogicalExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitLogicalExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type FunctionCallBooleanExpressionContext struct {
	BooleanExpressionContext
}

func NewFunctionCallBooleanExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *FunctionCallBooleanExpressionContext {
	var p = new(FunctionCallBooleanExpressionContext)

	InitEmptyBooleanExpressionContext(&p.BooleanExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*BooleanExpressionContext))

	return p
}

func (s *FunctionCallBooleanExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FunctionCallBooleanExpressionContext) FunctionCall() IFunctionCallContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFunctionCallContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFunctionCallContext)
}

func (s *FunctionCallBooleanExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterFunctionCallBooleanExpression(s)
	}
}

func (s *FunctionCallBooleanExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitFunctionCallBooleanExpression(s)
	}
}

func (s *FunctionCallBooleanExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitFunctionCallBooleanExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) BooleanExpression() (localctx IBooleanExpressionContext) {
	return p.booleanExpression(0)
}

func (p *ValidationExpressionParser) booleanExpression(_p int) (localctx IBooleanExpressionContext) {
	var _parentctx antlr.ParserRuleContext = p.GetParserRuleContext()

	_parentState := p.GetState()
	localctx = NewBooleanExpressionContext(p, p.GetParserRuleContext(), _parentState)
	var _prevctx IBooleanExpressionContext = localctx
	var _ antlr.ParserRuleContext = _prevctx // TODO: To prevent unused variable warning.
	_startState := 2
	p.EnterRecursionRule(localctx, 2, ValidationExpressionParserRULE_booleanExpression, _p)
	var _alt int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(32)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 0, p.GetParserRuleContext()) {
	case 1:
		localctx = NewComparisonBooleanExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx

		{
			p.SetState(26)
			p.ComparisonExpression()
		}

	case 2:
		localctx = NewFunctionCallBooleanExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(27)
			p.FunctionCall()
		}

	case 3:
		localctx = NewParenBooleanExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(28)
			p.Match(ValidationExpressionParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(29)
			p.booleanExpression(0)
		}
		{
			p.SetState(30)
			p.Match(ValidationExpressionParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}
	p.GetParserRuleContext().SetStop(p.GetTokenStream().LT(-1))
	p.SetState(40)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 1, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			if p.GetParseListeners() != nil {
				p.TriggerExitRuleEvent()
			}
			_prevctx = localctx
			localctx = NewLogicalExpressionContext(p, NewBooleanExpressionContext(p, _parentctx, _parentState))
			localctx.(*LogicalExpressionContext).left = _prevctx

			p.PushNewRecursionContext(localctx, _startState, ValidationExpressionParserRULE_booleanExpression)
			p.SetState(34)

			if !(p.Precpred(p.GetParserRuleContext(), 1)) {
				p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 1)", ""))
				goto errorExit
			}
			{
				p.SetState(35)
				p.LogicalOperator()
			}
			{
				p.SetState(36)

				var _x = p.booleanExpression(2)

				localctx.(*LogicalExpressionContext).right = _x
			}

		}
		p.SetState(42)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 1, p.GetParserRuleContext())
		if p.HasError() {
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.UnrollRecursionContexts(_parentctx)
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IComparisonExpressionContext is an interface to support dynamic dispatch.
type IComparisonExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetLeft returns the left rule contexts.
	GetLeft() IArithmeticExpressionContext

	// GetRight returns the right rule contexts.
	GetRight() IArithmeticExpressionContext

	// SetLeft sets the left rule contexts.
	SetLeft(IArithmeticExpressionContext)

	// SetRight sets the right rule contexts.
	SetRight(IArithmeticExpressionContext)

	// Getter signatures
	ComparisonOperator() IComparisonOperatorContext
	AllArithmeticExpression() []IArithmeticExpressionContext
	ArithmeticExpression(i int) IArithmeticExpressionContext

	// IsComparisonExpressionContext differentiates from other interfaces.
	IsComparisonExpressionContext()
}

type ComparisonExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	left   IArithmeticExpressionContext
	right  IArithmeticExpressionContext
}

func NewEmptyComparisonExpressionContext() *ComparisonExpressionContext {
	var p = new(ComparisonExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_comparisonExpression
	return p
}

func InitEmptyComparisonExpressionContext(p *ComparisonExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_comparisonExpression
}

func (*ComparisonExpressionContext) IsComparisonExpressionContext() {}

func NewComparisonExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ComparisonExpressionContext {
	var p = new(ComparisonExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_comparisonExpression

	return p
}

func (s *ComparisonExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ComparisonExpressionContext) GetLeft() IArithmeticExpressionContext { return s.left }

func (s *ComparisonExpressionContext) GetRight() IArithmeticExpressionContext { return s.right }

func (s *ComparisonExpressionContext) SetLeft(v IArithmeticExpressionContext) { s.left = v }

func (s *ComparisonExpressionContext) SetRight(v IArithmeticExpressionContext) { s.right = v }

func (s *ComparisonExpressionContext) ComparisonOperator() IComparisonOperatorContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IComparisonOperatorContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IComparisonOperatorContext)
}

func (s *ComparisonExpressionContext) AllArithmeticExpression() []IArithmeticExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			len++
		}
	}

	tst := make([]IArithmeticExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IArithmeticExpressionContext); ok {
			tst[i] = t.(IArithmeticExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ComparisonExpressionContext) ArithmeticExpression(i int) IArithmeticExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IArithmeticExpressionContext)
}

func (s *ComparisonExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ComparisonExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ComparisonExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterComparisonExpression(s)
	}
}

func (s *ComparisonExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitComparisonExpression(s)
	}
}

func (s *ComparisonExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitComparisonExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) ComparisonExpression() (localctx IComparisonExpressionContext) {
	localctx = NewComparisonExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 4, ValidationExpressionParserRULE_comparisonExpression)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(43)

		var _x = p.arithmeticExpression(0)

		localctx.(*ComparisonExpressionContext).left = _x
	}
	{
		p.SetState(44)
		p.ComparisonOperator()
	}
	{
		p.SetState(45)

		var _x = p.arithmeticExpression(0)

		localctx.(*ComparisonExpressionContext).right = _x
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IArithmeticExpressionContext is an interface to support dynamic dispatch.
type IArithmeticExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsArithmeticExpressionContext differentiates from other interfaces.
	IsArithmeticExpressionContext()
}

type ArithmeticExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyArithmeticExpressionContext() *ArithmeticExpressionContext {
	var p = new(ArithmeticExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_arithmeticExpression
	return p
}

func InitEmptyArithmeticExpressionContext(p *ArithmeticExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_arithmeticExpression
}

func (*ArithmeticExpressionContext) IsArithmeticExpressionContext() {}

func NewArithmeticExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ArithmeticExpressionContext {
	var p = new(ArithmeticExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_arithmeticExpression

	return p
}

func (s *ArithmeticExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ArithmeticExpressionContext) CopyAll(ctx *ArithmeticExpressionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *ArithmeticExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArithmeticExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type SubArithmeticExpressionContext struct {
	ArithmeticExpressionContext
	left     IArithmeticExpressionContext
	operator antlr.Token
	right    IArithmeticExpressionContext
}

func NewSubArithmeticExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SubArithmeticExpressionContext {
	var p = new(SubArithmeticExpressionContext)

	InitEmptyArithmeticExpressionContext(&p.ArithmeticExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ArithmeticExpressionContext))

	return p
}

func (s *SubArithmeticExpressionContext) GetOperator() antlr.Token { return s.operator }

func (s *SubArithmeticExpressionContext) SetOperator(v antlr.Token) { s.operator = v }

func (s *SubArithmeticExpressionContext) GetLeft() IArithmeticExpressionContext { return s.left }

func (s *SubArithmeticExpressionContext) GetRight() IArithmeticExpressionContext { return s.right }

func (s *SubArithmeticExpressionContext) SetLeft(v IArithmeticExpressionContext) { s.left = v }

func (s *SubArithmeticExpressionContext) SetRight(v IArithmeticExpressionContext) { s.right = v }

func (s *SubArithmeticExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SubArithmeticExpressionContext) AllArithmeticExpression() []IArithmeticExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			len++
		}
	}

	tst := make([]IArithmeticExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IArithmeticExpressionContext); ok {
			tst[i] = t.(IArithmeticExpressionContext)
			i++
		}
	}

	return tst
}

func (s *SubArithmeticExpressionContext) ArithmeticExpression(i int) IArithmeticExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IArithmeticExpressionContext)
}

func (s *SubArithmeticExpressionContext) MINUS() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserMINUS, 0)
}

func (s *SubArithmeticExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterSubArithmeticExpression(s)
	}
}

func (s *SubArithmeticExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitSubArithmeticExpression(s)
	}
}

func (s *SubArithmeticExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitSubArithmeticExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type MulArithmeticExpressionContext struct {
	ArithmeticExpressionContext
	left     IArithmeticExpressionContext
	operator antlr.Token
	right    IArithmeticExpressionContext
}

func NewMulArithmeticExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *MulArithmeticExpressionContext {
	var p = new(MulArithmeticExpressionContext)

	InitEmptyArithmeticExpressionContext(&p.ArithmeticExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ArithmeticExpressionContext))

	return p
}

func (s *MulArithmeticExpressionContext) GetOperator() antlr.Token { return s.operator }

func (s *MulArithmeticExpressionContext) SetOperator(v antlr.Token) { s.operator = v }

func (s *MulArithmeticExpressionContext) GetLeft() IArithmeticExpressionContext { return s.left }

func (s *MulArithmeticExpressionContext) GetRight() IArithmeticExpressionContext { return s.right }

func (s *MulArithmeticExpressionContext) SetLeft(v IArithmeticExpressionContext) { s.left = v }

func (s *MulArithmeticExpressionContext) SetRight(v IArithmeticExpressionContext) { s.right = v }

func (s *MulArithmeticExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *MulArithmeticExpressionContext) AllArithmeticExpression() []IArithmeticExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			len++
		}
	}

	tst := make([]IArithmeticExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IArithmeticExpressionContext); ok {
			tst[i] = t.(IArithmeticExpressionContext)
			i++
		}
	}

	return tst
}

func (s *MulArithmeticExpressionContext) ArithmeticExpression(i int) IArithmeticExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IArithmeticExpressionContext)
}

func (s *MulArithmeticExpressionContext) MULTIPLY() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserMULTIPLY, 0)
}

func (s *MulArithmeticExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterMulArithmeticExpression(s)
	}
}

func (s *MulArithmeticExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitMulArithmeticExpression(s)
	}
}

func (s *MulArithmeticExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitMulArithmeticExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type ParenArithmeticExpressionContext struct {
	ArithmeticExpressionContext
}

func NewParenArithmeticExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ParenArithmeticExpressionContext {
	var p = new(ParenArithmeticExpressionContext)

	InitEmptyArithmeticExpressionContext(&p.ArithmeticExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ArithmeticExpressionContext))

	return p
}

func (s *ParenArithmeticExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ParenArithmeticExpressionContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserLPAREN, 0)
}

func (s *ParenArithmeticExpressionContext) ArithmeticExpression() IArithmeticExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IArithmeticExpressionContext)
}

func (s *ParenArithmeticExpressionContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserRPAREN, 0)
}

func (s *ParenArithmeticExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterParenArithmeticExpression(s)
	}
}

func (s *ParenArithmeticExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitParenArithmeticExpression(s)
	}
}

func (s *ParenArithmeticExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitParenArithmeticExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type AddArithmeticExpressionContext struct {
	ArithmeticExpressionContext
	left     IArithmeticExpressionContext
	operator antlr.Token
	right    IArithmeticExpressionContext
}

func NewAddArithmeticExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *AddArithmeticExpressionContext {
	var p = new(AddArithmeticExpressionContext)

	InitEmptyArithmeticExpressionContext(&p.ArithmeticExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ArithmeticExpressionContext))

	return p
}

func (s *AddArithmeticExpressionContext) GetOperator() antlr.Token { return s.operator }

func (s *AddArithmeticExpressionContext) SetOperator(v antlr.Token) { s.operator = v }

func (s *AddArithmeticExpressionContext) GetLeft() IArithmeticExpressionContext { return s.left }

func (s *AddArithmeticExpressionContext) GetRight() IArithmeticExpressionContext { return s.right }

func (s *AddArithmeticExpressionContext) SetLeft(v IArithmeticExpressionContext) { s.left = v }

func (s *AddArithmeticExpressionContext) SetRight(v IArithmeticExpressionContext) { s.right = v }

func (s *AddArithmeticExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *AddArithmeticExpressionContext) AllArithmeticExpression() []IArithmeticExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			len++
		}
	}

	tst := make([]IArithmeticExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IArithmeticExpressionContext); ok {
			tst[i] = t.(IArithmeticExpressionContext)
			i++
		}
	}

	return tst
}

func (s *AddArithmeticExpressionContext) ArithmeticExpression(i int) IArithmeticExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IArithmeticExpressionContext)
}

func (s *AddArithmeticExpressionContext) PLUS() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserPLUS, 0)
}

func (s *AddArithmeticExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterAddArithmeticExpression(s)
	}
}

func (s *AddArithmeticExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitAddArithmeticExpression(s)
	}
}

func (s *AddArithmeticExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitAddArithmeticExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type DivArithmeticExpressionContext struct {
	ArithmeticExpressionContext
	left     IArithmeticExpressionContext
	operator antlr.Token
	right    IArithmeticExpressionContext
}

func NewDivArithmeticExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DivArithmeticExpressionContext {
	var p = new(DivArithmeticExpressionContext)

	InitEmptyArithmeticExpressionContext(&p.ArithmeticExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ArithmeticExpressionContext))

	return p
}

func (s *DivArithmeticExpressionContext) GetOperator() antlr.Token { return s.operator }

func (s *DivArithmeticExpressionContext) SetOperator(v antlr.Token) { s.operator = v }

func (s *DivArithmeticExpressionContext) GetLeft() IArithmeticExpressionContext { return s.left }

func (s *DivArithmeticExpressionContext) GetRight() IArithmeticExpressionContext { return s.right }

func (s *DivArithmeticExpressionContext) SetLeft(v IArithmeticExpressionContext) { s.left = v }

func (s *DivArithmeticExpressionContext) SetRight(v IArithmeticExpressionContext) { s.right = v }

func (s *DivArithmeticExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DivArithmeticExpressionContext) AllArithmeticExpression() []IArithmeticExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			len++
		}
	}

	tst := make([]IArithmeticExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IArithmeticExpressionContext); ok {
			tst[i] = t.(IArithmeticExpressionContext)
			i++
		}
	}

	return tst
}

func (s *DivArithmeticExpressionContext) ArithmeticExpression(i int) IArithmeticExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IArithmeticExpressionContext)
}

func (s *DivArithmeticExpressionContext) DIVIDE() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserDIVIDE, 0)
}

func (s *DivArithmeticExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterDivArithmeticExpression(s)
	}
}

func (s *DivArithmeticExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitDivArithmeticExpression(s)
	}
}

func (s *DivArithmeticExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitDivArithmeticExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type VariableExpressionContext struct {
	ArithmeticExpressionContext
}

func NewVariableExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *VariableExpressionContext {
	var p = new(VariableExpressionContext)

	InitEmptyArithmeticExpressionContext(&p.ArithmeticExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ArithmeticExpressionContext))

	return p
}

func (s *VariableExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariableExpressionContext) ValueExpression() IValueExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IValueExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IValueExpressionContext)
}

func (s *VariableExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterVariableExpression(s)
	}
}

func (s *VariableExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitVariableExpression(s)
	}
}

func (s *VariableExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitVariableExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) ArithmeticExpression() (localctx IArithmeticExpressionContext) {
	return p.arithmeticExpression(0)
}

func (p *ValidationExpressionParser) arithmeticExpression(_p int) (localctx IArithmeticExpressionContext) {
	var _parentctx antlr.ParserRuleContext = p.GetParserRuleContext()

	_parentState := p.GetState()
	localctx = NewArithmeticExpressionContext(p, p.GetParserRuleContext(), _parentState)
	var _prevctx IArithmeticExpressionContext = localctx
	var _ antlr.ParserRuleContext = _prevctx // TODO: To prevent unused variable warning.
	_startState := 6
	p.EnterRecursionRule(localctx, 6, ValidationExpressionParserRULE_arithmeticExpression, _p)
	var _alt int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(53)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case ValidationExpressionParserAT_AT, ValidationExpressionParserNUMBER, ValidationExpressionParserSTRING:
		localctx = NewVariableExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx

		{
			p.SetState(48)
			p.ValueExpression()
		}

	case ValidationExpressionParserLPAREN:
		localctx = NewParenArithmeticExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(49)
			p.Match(ValidationExpressionParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(50)
			p.arithmeticExpression(0)
		}
		{
			p.SetState(51)
			p.Match(ValidationExpressionParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}
	p.GetParserRuleContext().SetStop(p.GetTokenStream().LT(-1))
	p.SetState(69)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 4, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			if p.GetParseListeners() != nil {
				p.TriggerExitRuleEvent()
			}
			_prevctx = localctx
			p.SetState(67)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}

			switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 3, p.GetParserRuleContext()) {
			case 1:
				localctx = NewDivArithmeticExpressionContext(p, NewArithmeticExpressionContext(p, _parentctx, _parentState))
				localctx.(*DivArithmeticExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, ValidationExpressionParserRULE_arithmeticExpression)
				p.SetState(55)

				if !(p.Precpred(p.GetParserRuleContext(), 4)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 4)", ""))
					goto errorExit
				}
				{
					p.SetState(56)

					var _m = p.Match(ValidationExpressionParserDIVIDE)

					localctx.(*DivArithmeticExpressionContext).operator = _m
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(57)

					var _x = p.arithmeticExpression(5)

					localctx.(*DivArithmeticExpressionContext).right = _x
				}

			case 2:
				localctx = NewMulArithmeticExpressionContext(p, NewArithmeticExpressionContext(p, _parentctx, _parentState))
				localctx.(*MulArithmeticExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, ValidationExpressionParserRULE_arithmeticExpression)
				p.SetState(58)

				if !(p.Precpred(p.GetParserRuleContext(), 3)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 3)", ""))
					goto errorExit
				}
				{
					p.SetState(59)

					var _m = p.Match(ValidationExpressionParserMULTIPLY)

					localctx.(*MulArithmeticExpressionContext).operator = _m
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(60)

					var _x = p.arithmeticExpression(4)

					localctx.(*MulArithmeticExpressionContext).right = _x
				}

			case 3:
				localctx = NewAddArithmeticExpressionContext(p, NewArithmeticExpressionContext(p, _parentctx, _parentState))
				localctx.(*AddArithmeticExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, ValidationExpressionParserRULE_arithmeticExpression)
				p.SetState(61)

				if !(p.Precpred(p.GetParserRuleContext(), 2)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 2)", ""))
					goto errorExit
				}
				{
					p.SetState(62)

					var _m = p.Match(ValidationExpressionParserPLUS)

					localctx.(*AddArithmeticExpressionContext).operator = _m
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(63)

					var _x = p.arithmeticExpression(3)

					localctx.(*AddArithmeticExpressionContext).right = _x
				}

			case 4:
				localctx = NewSubArithmeticExpressionContext(p, NewArithmeticExpressionContext(p, _parentctx, _parentState))
				localctx.(*SubArithmeticExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, ValidationExpressionParserRULE_arithmeticExpression)
				p.SetState(64)

				if !(p.Precpred(p.GetParserRuleContext(), 1)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 1)", ""))
					goto errorExit
				}
				{
					p.SetState(65)

					var _m = p.Match(ValidationExpressionParserMINUS)

					localctx.(*SubArithmeticExpressionContext).operator = _m
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(66)

					var _x = p.arithmeticExpression(2)

					localctx.(*SubArithmeticExpressionContext).right = _x
				}

			case antlr.ATNInvalidAltNumber:
				goto errorExit
			}

		}
		p.SetState(71)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 4, p.GetParserRuleContext())
		if p.HasError() {
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.UnrollRecursionContexts(_parentctx)
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IComparisonOperatorContext is an interface to support dynamic dispatch.
type IComparisonOperatorContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	EQ() antlr.TerminalNode
	NEQ() antlr.TerminalNode
	LT() antlr.TerminalNode
	LTE() antlr.TerminalNode
	GT() antlr.TerminalNode
	GTE() antlr.TerminalNode

	// IsComparisonOperatorContext differentiates from other interfaces.
	IsComparisonOperatorContext()
}

type ComparisonOperatorContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyComparisonOperatorContext() *ComparisonOperatorContext {
	var p = new(ComparisonOperatorContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_comparisonOperator
	return p
}

func InitEmptyComparisonOperatorContext(p *ComparisonOperatorContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_comparisonOperator
}

func (*ComparisonOperatorContext) IsComparisonOperatorContext() {}

func NewComparisonOperatorContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ComparisonOperatorContext {
	var p = new(ComparisonOperatorContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_comparisonOperator

	return p
}

func (s *ComparisonOperatorContext) GetParser() antlr.Parser { return s.parser }

func (s *ComparisonOperatorContext) EQ() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserEQ, 0)
}

func (s *ComparisonOperatorContext) NEQ() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserNEQ, 0)
}

func (s *ComparisonOperatorContext) LT() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserLT, 0)
}

func (s *ComparisonOperatorContext) LTE() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserLTE, 0)
}

func (s *ComparisonOperatorContext) GT() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserGT, 0)
}

func (s *ComparisonOperatorContext) GTE() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserGTE, 0)
}

func (s *ComparisonOperatorContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ComparisonOperatorContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ComparisonOperatorContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterComparisonOperator(s)
	}
}

func (s *ComparisonOperatorContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitComparisonOperator(s)
	}
}

func (s *ComparisonOperatorContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitComparisonOperator(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) ComparisonOperator() (localctx IComparisonOperatorContext) {
	localctx = NewComparisonOperatorContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 8, ValidationExpressionParserRULE_comparisonOperator)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(72)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&32256) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IValueExpressionContext is an interface to support dynamic dispatch.
type IValueExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	VariableNameExpression() IVariableNameExpressionContext
	LiteralExpression() ILiteralExpressionContext

	// IsValueExpressionContext differentiates from other interfaces.
	IsValueExpressionContext()
}

type ValueExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyValueExpressionContext() *ValueExpressionContext {
	var p = new(ValueExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_valueExpression
	return p
}

func InitEmptyValueExpressionContext(p *ValueExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_valueExpression
}

func (*ValueExpressionContext) IsValueExpressionContext() {}

func NewValueExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ValueExpressionContext {
	var p = new(ValueExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_valueExpression

	return p
}

func (s *ValueExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ValueExpressionContext) VariableNameExpression() IVariableNameExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableNameExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableNameExpressionContext)
}

func (s *ValueExpressionContext) LiteralExpression() ILiteralExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILiteralExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILiteralExpressionContext)
}

func (s *ValueExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ValueExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ValueExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterValueExpression(s)
	}
}

func (s *ValueExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitValueExpression(s)
	}
}

func (s *ValueExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitValueExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) ValueExpression() (localctx IValueExpressionContext) {
	localctx = NewValueExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 10, ValidationExpressionParserRULE_valueExpression)
	p.SetState(76)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case ValidationExpressionParserAT_AT:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(74)
			p.VariableNameExpression()
		}

	case ValidationExpressionParserNUMBER, ValidationExpressionParserSTRING:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(75)
			p.LiteralExpression()
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ILiteralExpressionContext is an interface to support dynamic dispatch.
type ILiteralExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	NUMBER() antlr.TerminalNode
	STRING() antlr.TerminalNode

	// IsLiteralExpressionContext differentiates from other interfaces.
	IsLiteralExpressionContext()
}

type LiteralExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLiteralExpressionContext() *LiteralExpressionContext {
	var p = new(LiteralExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_literalExpression
	return p
}

func InitEmptyLiteralExpressionContext(p *LiteralExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_literalExpression
}

func (*LiteralExpressionContext) IsLiteralExpressionContext() {}

func NewLiteralExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LiteralExpressionContext {
	var p = new(LiteralExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_literalExpression

	return p
}

func (s *LiteralExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *LiteralExpressionContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserNUMBER, 0)
}

func (s *LiteralExpressionContext) STRING() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserSTRING, 0)
}

func (s *LiteralExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LiteralExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LiteralExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterLiteralExpression(s)
	}
}

func (s *LiteralExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitLiteralExpression(s)
	}
}

func (s *LiteralExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitLiteralExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) LiteralExpression() (localctx ILiteralExpressionContext) {
	localctx = NewLiteralExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 12, ValidationExpressionParserRULE_literalExpression)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(78)
		_la = p.GetTokenStream().LA(1)

		if !(_la == ValidationExpressionParserNUMBER || _la == ValidationExpressionParserSTRING) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IVariableNameExpressionContext is an interface to support dynamic dispatch.
type IVariableNameExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetReportName returns the reportName token.
	GetReportName() antlr.Token

	// GetVarName returns the varName token.
	GetVarName() antlr.Token

	// SetReportName sets the reportName token.
	SetReportName(antlr.Token)

	// SetVarName sets the varName token.
	SetVarName(antlr.Token)

	// Getter signatures
	AT_AT() antlr.TerminalNode
	DOT() antlr.TerminalNode
	AllIDENTIFIER() []antlr.TerminalNode
	IDENTIFIER(i int) antlr.TerminalNode

	// IsVariableNameExpressionContext differentiates from other interfaces.
	IsVariableNameExpressionContext()
}

type VariableNameExpressionContext struct {
	antlr.BaseParserRuleContext
	parser     antlr.Parser
	reportName antlr.Token
	varName    antlr.Token
}

func NewEmptyVariableNameExpressionContext() *VariableNameExpressionContext {
	var p = new(VariableNameExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_variableNameExpression
	return p
}

func InitEmptyVariableNameExpressionContext(p *VariableNameExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_variableNameExpression
}

func (*VariableNameExpressionContext) IsVariableNameExpressionContext() {}

func NewVariableNameExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VariableNameExpressionContext {
	var p = new(VariableNameExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_variableNameExpression

	return p
}

func (s *VariableNameExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *VariableNameExpressionContext) GetReportName() antlr.Token { return s.reportName }

func (s *VariableNameExpressionContext) GetVarName() antlr.Token { return s.varName }

func (s *VariableNameExpressionContext) SetReportName(v antlr.Token) { s.reportName = v }

func (s *VariableNameExpressionContext) SetVarName(v antlr.Token) { s.varName = v }

func (s *VariableNameExpressionContext) AT_AT() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserAT_AT, 0)
}

func (s *VariableNameExpressionContext) DOT() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserDOT, 0)
}

func (s *VariableNameExpressionContext) AllIDENTIFIER() []antlr.TerminalNode {
	return s.GetTokens(ValidationExpressionParserIDENTIFIER)
}

func (s *VariableNameExpressionContext) IDENTIFIER(i int) antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserIDENTIFIER, i)
}

func (s *VariableNameExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariableNameExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *VariableNameExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterVariableNameExpression(s)
	}
}

func (s *VariableNameExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitVariableNameExpression(s)
	}
}

func (s *VariableNameExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitVariableNameExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) VariableNameExpression() (localctx IVariableNameExpressionContext) {
	localctx = NewVariableNameExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 14, ValidationExpressionParserRULE_variableNameExpression)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(80)
		p.Match(ValidationExpressionParserAT_AT)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(81)

		var _m = p.Match(ValidationExpressionParserIDENTIFIER)

		localctx.(*VariableNameExpressionContext).reportName = _m
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(82)
		p.Match(ValidationExpressionParserDOT)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(83)

		var _m = p.Match(ValidationExpressionParserIDENTIFIER)

		localctx.(*VariableNameExpressionContext).varName = _m
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// ILogicalOperatorContext is an interface to support dynamic dispatch.
type ILogicalOperatorContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	AND() antlr.TerminalNode
	OR() antlr.TerminalNode

	// IsLogicalOperatorContext differentiates from other interfaces.
	IsLogicalOperatorContext()
}

type LogicalOperatorContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLogicalOperatorContext() *LogicalOperatorContext {
	var p = new(LogicalOperatorContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_logicalOperator
	return p
}

func InitEmptyLogicalOperatorContext(p *LogicalOperatorContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_logicalOperator
}

func (*LogicalOperatorContext) IsLogicalOperatorContext() {}

func NewLogicalOperatorContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LogicalOperatorContext {
	var p = new(LogicalOperatorContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_logicalOperator

	return p
}

func (s *LogicalOperatorContext) GetParser() antlr.Parser { return s.parser }

func (s *LogicalOperatorContext) AND() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserAND, 0)
}

func (s *LogicalOperatorContext) OR() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserOR, 0)
}

func (s *LogicalOperatorContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalOperatorContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LogicalOperatorContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterLogicalOperator(s)
	}
}

func (s *LogicalOperatorContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitLogicalOperator(s)
	}
}

func (s *LogicalOperatorContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitLogicalOperator(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) LogicalOperator() (localctx ILogicalOperatorContext) {
	localctx = NewLogicalOperatorContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 16, ValidationExpressionParserRULE_logicalOperator)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(85)
		_la = p.GetTokenStream().LA(1)

		if !(_la == ValidationExpressionParserAND || _la == ValidationExpressionParserOR) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IFunctionCallContext is an interface to support dynamic dispatch.
type IFunctionCallContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsFunctionCallContext differentiates from other interfaces.
	IsFunctionCallContext()
}

type FunctionCallContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFunctionCallContext() *FunctionCallContext {
	var p = new(FunctionCallContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_functionCall
	return p
}

func InitEmptyFunctionCallContext(p *FunctionCallContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_functionCall
}

func (*FunctionCallContext) IsFunctionCallContext() {}

func NewFunctionCallContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FunctionCallContext {
	var p = new(FunctionCallContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_functionCall

	return p
}

func (s *FunctionCallContext) GetParser() antlr.Parser { return s.parser }

func (s *FunctionCallContext) CopyAll(ctx *FunctionCallContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *FunctionCallContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FunctionCallContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type CheckTypeFunctionCallContext struct {
	FunctionCallContext
}

func NewCheckTypeFunctionCallContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *CheckTypeFunctionCallContext {
	var p = new(CheckTypeFunctionCallContext)

	InitEmptyFunctionCallContext(&p.FunctionCallContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionCallContext))

	return p
}

func (s *CheckTypeFunctionCallContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *CheckTypeFunctionCallContext) CHECK_TYPE() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserCHECK_TYPE, 0)
}

func (s *CheckTypeFunctionCallContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserLPAREN, 0)
}

func (s *CheckTypeFunctionCallContext) VariableNameExpression() IVariableNameExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IVariableNameExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IVariableNameExpressionContext)
}

func (s *CheckTypeFunctionCallContext) COMMA() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserCOMMA, 0)
}

func (s *CheckTypeFunctionCallContext) DataType() IDataTypeContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDataTypeContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDataTypeContext)
}

func (s *CheckTypeFunctionCallContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserRPAREN, 0)
}

func (s *CheckTypeFunctionCallContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterCheckTypeFunctionCall(s)
	}
}

func (s *CheckTypeFunctionCallContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitCheckTypeFunctionCall(s)
	}
}

func (s *CheckTypeFunctionCallContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitCheckTypeFunctionCall(s)

	default:
		return t.VisitChildren(s)
	}
}

type ThresholdFunctionCallContext struct {
	FunctionCallContext
}

func NewThresholdFunctionCallContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ThresholdFunctionCallContext {
	var p = new(ThresholdFunctionCallContext)

	InitEmptyFunctionCallContext(&p.FunctionCallContext)
	p.parser = parser
	p.CopyAll(ctx.(*FunctionCallContext))

	return p
}

func (s *ThresholdFunctionCallContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ThresholdFunctionCallContext) THRESHOLD() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserTHRESHOLD, 0)
}

func (s *ThresholdFunctionCallContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserLPAREN, 0)
}

func (s *ThresholdFunctionCallContext) AllArithmeticExpression() []IArithmeticExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			len++
		}
	}

	tst := make([]IArithmeticExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IArithmeticExpressionContext); ok {
			tst[i] = t.(IArithmeticExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ThresholdFunctionCallContext) ArithmeticExpression(i int) IArithmeticExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IArithmeticExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IArithmeticExpressionContext)
}

func (s *ThresholdFunctionCallContext) COMMA() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserCOMMA, 0)
}

func (s *ThresholdFunctionCallContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserRPAREN, 0)
}

func (s *ThresholdFunctionCallContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterThresholdFunctionCall(s)
	}
}

func (s *ThresholdFunctionCallContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitThresholdFunctionCall(s)
	}
}

func (s *ThresholdFunctionCallContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitThresholdFunctionCall(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) FunctionCall() (localctx IFunctionCallContext) {
	localctx = NewFunctionCallContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 18, ValidationExpressionParserRULE_functionCall)
	p.SetState(101)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case ValidationExpressionParserCHECK_TYPE:
		localctx = NewCheckTypeFunctionCallContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(87)
			p.Match(ValidationExpressionParserCHECK_TYPE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(88)
			p.Match(ValidationExpressionParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(89)
			p.VariableNameExpression()
		}
		{
			p.SetState(90)
			p.Match(ValidationExpressionParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(91)
			p.DataType()
		}
		{
			p.SetState(92)
			p.Match(ValidationExpressionParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case ValidationExpressionParserTHRESHOLD:
		localctx = NewThresholdFunctionCallContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(94)
			p.Match(ValidationExpressionParserTHRESHOLD)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(95)
			p.Match(ValidationExpressionParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(96)
			p.arithmeticExpression(0)
		}
		{
			p.SetState(97)
			p.Match(ValidationExpressionParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(98)
			p.arithmeticExpression(0)
		}
		{
			p.SetState(99)
			p.Match(ValidationExpressionParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	default:
		p.SetError(antlr.NewNoViableAltException(p, nil, nil, nil, nil, nil))
		goto errorExit
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

// IDataTypeContext is an interface to support dynamic dispatch.
type IDataTypeContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	STRING_TYPE() antlr.TerminalNode
	INTEGER_TYPE() antlr.TerminalNode
	BOOLEAN_TYPE() antlr.TerminalNode
	DATE_TYPE() antlr.TerminalNode
	DOUBLE_TYPE() antlr.TerminalNode
	LONG_TYPE() antlr.TerminalNode

	// IsDataTypeContext differentiates from other interfaces.
	IsDataTypeContext()
}

type DataTypeContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyDataTypeContext() *DataTypeContext {
	var p = new(DataTypeContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_dataType
	return p
}

func InitEmptyDataTypeContext(p *DataTypeContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = ValidationExpressionParserRULE_dataType
}

func (*DataTypeContext) IsDataTypeContext() {}

func NewDataTypeContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DataTypeContext {
	var p = new(DataTypeContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = ValidationExpressionParserRULE_dataType

	return p
}

func (s *DataTypeContext) GetParser() antlr.Parser { return s.parser }

func (s *DataTypeContext) STRING_TYPE() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserSTRING_TYPE, 0)
}

func (s *DataTypeContext) INTEGER_TYPE() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserINTEGER_TYPE, 0)
}

func (s *DataTypeContext) BOOLEAN_TYPE() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserBOOLEAN_TYPE, 0)
}

func (s *DataTypeContext) DATE_TYPE() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserDATE_TYPE, 0)
}

func (s *DataTypeContext) DOUBLE_TYPE() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserDOUBLE_TYPE, 0)
}

func (s *DataTypeContext) LONG_TYPE() antlr.TerminalNode {
	return s.GetToken(ValidationExpressionParserLONG_TYPE, 0)
}

func (s *DataTypeContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DataTypeContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DataTypeContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.EnterDataType(s)
	}
}

func (s *DataTypeContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(ValidationExpressionParserListener); ok {
		listenerT.ExitDataType(s)
	}
}

func (s *DataTypeContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case ValidationExpressionParserVisitor:
		return t.VisitDataType(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *ValidationExpressionParser) DataType() (localctx IDataTypeContext) {
	localctx = NewDataTypeContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 20, ValidationExpressionParserRULE_dataType)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(103)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&4128768) != 0) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}

errorExit:
	if p.HasError() {
		v := p.GetError()
		localctx.SetException(v)
		p.GetErrorHandler().ReportError(p, v)
		p.GetErrorHandler().Recover(p, v)
		p.SetError(nil)
	}
	p.ExitRule()
	return localctx
	goto errorExit // Trick to prevent compiler error if the label is not used
}

func (p *ValidationExpressionParser) Sempred(localctx antlr.RuleContext, ruleIndex, predIndex int) bool {
	switch ruleIndex {
	case 1:
		var t *BooleanExpressionContext = nil
		if localctx != nil {
			t = localctx.(*BooleanExpressionContext)
		}
		return p.BooleanExpression_Sempred(t, predIndex)

	case 3:
		var t *ArithmeticExpressionContext = nil
		if localctx != nil {
			t = localctx.(*ArithmeticExpressionContext)
		}
		return p.ArithmeticExpression_Sempred(t, predIndex)

	default:
		panic("No predicate with index: " + fmt.Sprint(ruleIndex))
	}
}

func (p *ValidationExpressionParser) BooleanExpression_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	switch predIndex {
	case 0:
		return p.Precpred(p.GetParserRuleContext(), 1)

	default:
		panic("No predicate with index: " + fmt.Sprint(predIndex))
	}
}

func (p *ValidationExpressionParser) ArithmeticExpression_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	switch predIndex {
	case 1:
		return p.Precpred(p.GetParserRuleContext(), 4)

	case 2:
		return p.Precpred(p.GetParserRuleContext(), 3)

	case 3:
		return p.Precpred(p.GetParserRuleContext(), 2)

	case 4:
		return p.Precpred(p.GetParserRuleContext(), 1)

	default:
		panic("No predicate with index: " + fmt.Sprint(predIndex))
	}
}
