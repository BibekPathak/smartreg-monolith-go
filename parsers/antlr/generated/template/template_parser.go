// Code generated from TemplateParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package template // TemplateParser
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

type TemplateParser struct {
	*antlr.BaseParser
}

var TemplateParserParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func templateparserParserInit() {
	staticData := &TemplateParserParserStaticData
	staticData.LiteralNames = []string{
		"", "'Q#'", "'Y#'", "'$$'", "'##'", "'$#'", "'@@'", "'#@'", "'Q@'",
		"'Y@'", "'{'", "'}'", "'.'", "'='", "'!='", "','", "'''", "';'", "'~~'",
		"'~!'", "'('", "')'", "'IN'", "'NOT'", "'subTotal'", "'rowsAfter'",
		"'filter'", "'lookupData'", "'pickFirst'", "'lookBack'", "'defaultValue'",
		"'int'", "'string'", "'decimal'",
	}
	staticData.SymbolicNames = []string{
		"", "HASH_QUARTER", "HASH_YEAR", "DOLLAR", "HASH", "DOLLAR_HASH", "AT_AT",
		"HASH_AT", "QUARTER_AT", "YEAR_AT", "LPAREN", "RPAREN", "DOT", "EQUAL",
		"NOT_EQUAL", "COMMA", "QUOTE", "SEMICOLON", "TILDA_TILDA", "TILDA_EXCLAIMATION",
		"LBRACKET", "RBRACKET", "IN", "NOT", "SUBTOTAL", "ROWS_AFTER", "FILTER",
		"LOOKUP_DATA", "PICK_FIRST", "LOOK_BACK", "DEFAULT_VALUE", "INT", "STR",
		"DEC", "WS", "LINE_COMMENT", "COMMENT", "STRING", "NUMBER", "IDENTIFIER",
	}
	staticData.RuleNames = []string{
		"templateExpression", "variableNameExpression", "templateCondition",
		"dataObject", "dataObjectColumn", "subTotal", "rowsAfter", "filter",
		"filterValues", "filterCol", "filterColValue", "filterInColValue", "filterColListValue",
		"lookupData", "lookBack", "lookupBackValue", "pickFirst", "defaultValue",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 1, 39, 189, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2, 4, 7,
		4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2, 10, 7,
		10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15, 7, 15,
		2, 16, 7, 16, 2, 17, 7, 17, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1,
		0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1,
		0, 3, 0, 57, 8, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0,
		3, 0, 68, 8, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 3, 1, 76, 8, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 3, 1, 86, 8, 1, 3, 1, 88,
		8, 1, 1, 2, 1, 2, 1, 2, 3, 2, 93, 8, 2, 1, 2, 1, 2, 1, 2, 3, 2, 98, 8,
		2, 1, 2, 1, 2, 1, 2, 3, 2, 103, 8, 2, 1, 2, 1, 2, 1, 2, 3, 2, 108, 8, 2,
		1, 2, 1, 2, 1, 2, 3, 2, 113, 8, 2, 3, 2, 115, 8, 2, 1, 3, 1, 3, 1, 4, 1,
		4, 1, 5, 1, 5, 1, 5, 1, 5, 1, 5, 1, 6, 1, 6, 1, 7, 1, 7, 1, 7, 1, 7, 5,
		7, 132, 8, 7, 10, 7, 12, 7, 135, 9, 7, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8, 1,
		8, 3, 8, 143, 8, 8, 1, 8, 1, 8, 1, 8, 3, 8, 148, 8, 8, 1, 9, 1, 9, 1, 10,
		1, 10, 1, 11, 1, 11, 1, 11, 1, 11, 5, 11, 158, 8, 11, 10, 11, 12, 11, 161,
		9, 11, 1, 11, 1, 11, 1, 12, 1, 12, 1, 13, 1, 13, 1, 13, 1, 13, 5, 13, 171,
		8, 13, 10, 13, 12, 13, 174, 9, 13, 1, 14, 1, 14, 1, 14, 1, 14, 1, 15, 1,
		15, 1, 16, 1, 16, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 0, 0, 18, 0,
		2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 24, 26, 28, 30, 32, 34, 0, 8, 1,
		0, 1, 5, 1, 0, 1, 4, 1, 0, 17, 18, 1, 0, 3, 5, 1, 0, 6, 9, 2, 0, 15, 15,
		19, 19, 1, 0, 13, 14, 1, 0, 31, 33, 191, 0, 67, 1, 0, 0, 0, 2, 87, 1, 0,
		0, 0, 4, 114, 1, 0, 0, 0, 6, 116, 1, 0, 0, 0, 8, 118, 1, 0, 0, 0, 10, 120,
		1, 0, 0, 0, 12, 125, 1, 0, 0, 0, 14, 127, 1, 0, 0, 0, 16, 147, 1, 0, 0,
		0, 18, 149, 1, 0, 0, 0, 20, 151, 1, 0, 0, 0, 22, 153, 1, 0, 0, 0, 24, 164,
		1, 0, 0, 0, 26, 166, 1, 0, 0, 0, 28, 175, 1, 0, 0, 0, 30, 179, 1, 0, 0,
		0, 32, 181, 1, 0, 0, 0, 34, 183, 1, 0, 0, 0, 36, 37, 3, 2, 1, 0, 37, 38,
		5, 0, 0, 1, 38, 68, 1, 0, 0, 0, 39, 40, 7, 0, 0, 0, 40, 41, 3, 6, 3, 0,
		41, 42, 5, 12, 0, 0, 42, 43, 3, 8, 4, 0, 43, 44, 5, 10, 0, 0, 44, 45, 3,
		4, 2, 0, 45, 46, 5, 11, 0, 0, 46, 47, 5, 0, 0, 1, 47, 68, 1, 0, 0, 0, 48,
		49, 7, 1, 0, 0, 49, 50, 3, 6, 3, 0, 50, 51, 5, 12, 0, 0, 51, 52, 3, 8,
		4, 0, 52, 53, 5, 10, 0, 0, 53, 56, 3, 32, 16, 0, 54, 55, 7, 2, 0, 0, 55,
		57, 3, 34, 17, 0, 56, 54, 1, 0, 0, 0, 56, 57, 1, 0, 0, 0, 57, 58, 1, 0,
		0, 0, 58, 59, 5, 11, 0, 0, 59, 60, 5, 0, 0, 1, 60, 68, 1, 0, 0, 0, 61,
		62, 7, 3, 0, 0, 62, 63, 3, 6, 3, 0, 63, 64, 5, 12, 0, 0, 64, 65, 3, 8,
		4, 0, 65, 66, 5, 0, 0, 1, 66, 68, 1, 0, 0, 0, 67, 36, 1, 0, 0, 0, 67, 39,
		1, 0, 0, 0, 67, 48, 1, 0, 0, 0, 67, 61, 1, 0, 0, 0, 68, 1, 1, 0, 0, 0,
		69, 70, 7, 4, 0, 0, 70, 75, 5, 39, 0, 0, 71, 72, 5, 10, 0, 0, 72, 73, 3,
		34, 17, 0, 73, 74, 5, 11, 0, 0, 74, 76, 1, 0, 0, 0, 75, 71, 1, 0, 0, 0,
		75, 76, 1, 0, 0, 0, 76, 88, 1, 0, 0, 0, 77, 78, 7, 4, 0, 0, 78, 79, 5,
		39, 0, 0, 79, 80, 5, 12, 0, 0, 80, 85, 5, 39, 0, 0, 81, 82, 5, 10, 0, 0,
		82, 83, 3, 34, 17, 0, 83, 84, 5, 11, 0, 0, 84, 86, 1, 0, 0, 0, 85, 81,
		1, 0, 0, 0, 85, 86, 1, 0, 0, 0, 86, 88, 1, 0, 0, 0, 87, 69, 1, 0, 0, 0,
		87, 77, 1, 0, 0, 0, 88, 3, 1, 0, 0, 0, 89, 92, 3, 10, 5, 0, 90, 91, 7,
		2, 0, 0, 91, 93, 3, 4, 2, 0, 92, 90, 1, 0, 0, 0, 92, 93, 1, 0, 0, 0, 93,
		115, 1, 0, 0, 0, 94, 97, 3, 26, 13, 0, 95, 96, 7, 2, 0, 0, 96, 98, 3, 4,
		2, 0, 97, 95, 1, 0, 0, 0, 97, 98, 1, 0, 0, 0, 98, 115, 1, 0, 0, 0, 99,
		102, 3, 14, 7, 0, 100, 101, 7, 2, 0, 0, 101, 103, 3, 4, 2, 0, 102, 100,
		1, 0, 0, 0, 102, 103, 1, 0, 0, 0, 103, 115, 1, 0, 0, 0, 104, 107, 3, 28,
		14, 0, 105, 106, 7, 2, 0, 0, 106, 108, 3, 4, 2, 0, 107, 105, 1, 0, 0, 0,
		107, 108, 1, 0, 0, 0, 108, 115, 1, 0, 0, 0, 109, 112, 3, 34, 17, 0, 110,
		111, 7, 2, 0, 0, 111, 113, 3, 4, 2, 0, 112, 110, 1, 0, 0, 0, 112, 113,
		1, 0, 0, 0, 113, 115, 1, 0, 0, 0, 114, 89, 1, 0, 0, 0, 114, 94, 1, 0, 0,
		0, 114, 99, 1, 0, 0, 0, 114, 104, 1, 0, 0, 0, 114, 109, 1, 0, 0, 0, 115,
		5, 1, 0, 0, 0, 116, 117, 5, 39, 0, 0, 117, 7, 1, 0, 0, 0, 118, 119, 5,
		39, 0, 0, 119, 9, 1, 0, 0, 0, 120, 121, 5, 24, 0, 0, 121, 122, 5, 25, 0,
		0, 122, 123, 5, 13, 0, 0, 123, 124, 3, 12, 6, 0, 124, 11, 1, 0, 0, 0, 125,
		126, 5, 38, 0, 0, 126, 13, 1, 0, 0, 0, 127, 128, 5, 26, 0, 0, 128, 133,
		3, 16, 8, 0, 129, 130, 7, 5, 0, 0, 130, 132, 3, 16, 8, 0, 131, 129, 1,
		0, 0, 0, 132, 135, 1, 0, 0, 0, 133, 131, 1, 0, 0, 0, 133, 134, 1, 0, 0,
		0, 134, 15, 1, 0, 0, 0, 135, 133, 1, 0, 0, 0, 136, 137, 3, 18, 9, 0, 137,
		138, 7, 6, 0, 0, 138, 139, 3, 20, 10, 0, 139, 148, 1, 0, 0, 0, 140, 142,
		3, 18, 9, 0, 141, 143, 5, 23, 0, 0, 142, 141, 1, 0, 0, 0, 142, 143, 1,
		0, 0, 0, 143, 144, 1, 0, 0, 0, 144, 145, 5, 22, 0, 0, 145, 146, 3, 22,
		11, 0, 146, 148, 1, 0, 0, 0, 147, 136, 1, 0, 0, 0, 147, 140, 1, 0, 0, 0,
		148, 17, 1, 0, 0, 0, 149, 150, 5, 39, 0, 0, 150, 19, 1, 0, 0, 0, 151, 152,
		5, 37, 0, 0, 152, 21, 1, 0, 0, 0, 153, 154, 5, 20, 0, 0, 154, 159, 3, 24,
		12, 0, 155, 156, 7, 5, 0, 0, 156, 158, 3, 24, 12, 0, 157, 155, 1, 0, 0,
		0, 158, 161, 1, 0, 0, 0, 159, 157, 1, 0, 0, 0, 159, 160, 1, 0, 0, 0, 160,
		162, 1, 0, 0, 0, 161, 159, 1, 0, 0, 0, 162, 163, 5, 21, 0, 0, 163, 23,
		1, 0, 0, 0, 164, 165, 5, 37, 0, 0, 165, 25, 1, 0, 0, 0, 166, 167, 5, 27,
		0, 0, 167, 172, 3, 16, 8, 0, 168, 169, 7, 5, 0, 0, 169, 171, 3, 16, 8,
		0, 170, 168, 1, 0, 0, 0, 171, 174, 1, 0, 0, 0, 172, 170, 1, 0, 0, 0, 172,
		173, 1, 0, 0, 0, 173, 27, 1, 0, 0, 0, 174, 172, 1, 0, 0, 0, 175, 176, 5,
		29, 0, 0, 176, 177, 5, 13, 0, 0, 177, 178, 3, 30, 15, 0, 178, 29, 1, 0,
		0, 0, 179, 180, 5, 38, 0, 0, 180, 31, 1, 0, 0, 0, 181, 182, 5, 28, 0, 0,
		182, 33, 1, 0, 0, 0, 183, 184, 5, 30, 0, 0, 184, 185, 5, 37, 0, 0, 185,
		186, 7, 5, 0, 0, 186, 187, 7, 7, 0, 0, 187, 35, 1, 0, 0, 0, 16, 56, 67,
		75, 85, 87, 92, 97, 102, 107, 112, 114, 133, 142, 147, 159, 172,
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

// TemplateParserInit initializes any static state used to implement TemplateParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewTemplateParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func TemplateParserInit() {
	staticData := &TemplateParserParserStaticData
	staticData.once.Do(templateparserParserInit)
}

// NewTemplateParser produces a new parser instance for the optional input antlr.TokenStream.
func NewTemplateParser(input antlr.TokenStream) *TemplateParser {
	TemplateParserInit()
	this := new(TemplateParser)
	this.BaseParser = antlr.NewBaseParser(input)
	staticData := &TemplateParserParserStaticData
	this.Interpreter = antlr.NewParserATNSimulator(this, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	this.RuleNames = staticData.RuleNames
	this.LiteralNames = staticData.LiteralNames
	this.SymbolicNames = staticData.SymbolicNames
	this.GrammarFileName = "TemplateParser.g4"

	return this
}

// TemplateParser tokens.
const (
	TemplateParserEOF                = antlr.TokenEOF
	TemplateParserHASH_QUARTER       = 1
	TemplateParserHASH_YEAR          = 2
	TemplateParserDOLLAR             = 3
	TemplateParserHASH               = 4
	TemplateParserDOLLAR_HASH        = 5
	TemplateParserAT_AT              = 6
	TemplateParserHASH_AT            = 7
	TemplateParserQUARTER_AT         = 8
	TemplateParserYEAR_AT            = 9
	TemplateParserLPAREN             = 10
	TemplateParserRPAREN             = 11
	TemplateParserDOT                = 12
	TemplateParserEQUAL              = 13
	TemplateParserNOT_EQUAL          = 14
	TemplateParserCOMMA              = 15
	TemplateParserQUOTE              = 16
	TemplateParserSEMICOLON          = 17
	TemplateParserTILDA_TILDA        = 18
	TemplateParserTILDA_EXCLAIMATION = 19
	TemplateParserLBRACKET           = 20
	TemplateParserRBRACKET           = 21
	TemplateParserIN                 = 22
	TemplateParserNOT                = 23
	TemplateParserSUBTOTAL           = 24
	TemplateParserROWS_AFTER         = 25
	TemplateParserFILTER             = 26
	TemplateParserLOOKUP_DATA        = 27
	TemplateParserPICK_FIRST         = 28
	TemplateParserLOOK_BACK          = 29
	TemplateParserDEFAULT_VALUE      = 30
	TemplateParserINT                = 31
	TemplateParserSTR                = 32
	TemplateParserDEC                = 33
	TemplateParserWS                 = 34
	TemplateParserLINE_COMMENT       = 35
	TemplateParserCOMMENT            = 36
	TemplateParserSTRING             = 37
	TemplateParserNUMBER             = 38
	TemplateParserIDENTIFIER         = 39
)

// TemplateParser rules.
const (
	TemplateParserRULE_templateExpression     = 0
	TemplateParserRULE_variableNameExpression = 1
	TemplateParserRULE_templateCondition      = 2
	TemplateParserRULE_dataObject             = 3
	TemplateParserRULE_dataObjectColumn       = 4
	TemplateParserRULE_subTotal               = 5
	TemplateParserRULE_rowsAfter              = 6
	TemplateParserRULE_filter                 = 7
	TemplateParserRULE_filterValues           = 8
	TemplateParserRULE_filterCol              = 9
	TemplateParserRULE_filterColValue         = 10
	TemplateParserRULE_filterInColValue       = 11
	TemplateParserRULE_filterColListValue     = 12
	TemplateParserRULE_lookupData             = 13
	TemplateParserRULE_lookBack               = 14
	TemplateParserRULE_lookupBackValue        = 15
	TemplateParserRULE_pickFirst              = 16
	TemplateParserRULE_defaultValue           = 17
)

// ITemplateExpressionContext is an interface to support dynamic dispatch.
type ITemplateExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	VariableNameExpression() IVariableNameExpressionContext
	EOF() antlr.TerminalNode
	DataObject() IDataObjectContext
	DOT() antlr.TerminalNode
	DataObjectColumn() IDataObjectColumnContext
	LPAREN() antlr.TerminalNode
	TemplateCondition() ITemplateConditionContext
	RPAREN() antlr.TerminalNode
	HASH_QUARTER() antlr.TerminalNode
	HASH_YEAR() antlr.TerminalNode
	DOLLAR() antlr.TerminalNode
	HASH() antlr.TerminalNode
	DOLLAR_HASH() antlr.TerminalNode
	PickFirst() IPickFirstContext
	DefaultValue() IDefaultValueContext
	SEMICOLON() antlr.TerminalNode
	TILDA_TILDA() antlr.TerminalNode

	// IsTemplateExpressionContext differentiates from other interfaces.
	IsTemplateExpressionContext()
}

type TemplateExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyTemplateExpressionContext() *TemplateExpressionContext {
	var p = new(TemplateExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_templateExpression
	return p
}

func InitEmptyTemplateExpressionContext(p *TemplateExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_templateExpression
}

func (*TemplateExpressionContext) IsTemplateExpressionContext() {}

func NewTemplateExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *TemplateExpressionContext {
	var p = new(TemplateExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_templateExpression

	return p
}

func (s *TemplateExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *TemplateExpressionContext) VariableNameExpression() IVariableNameExpressionContext {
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

func (s *TemplateExpressionContext) EOF() antlr.TerminalNode {
	return s.GetToken(TemplateParserEOF, 0)
}

func (s *TemplateExpressionContext) DataObject() IDataObjectContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDataObjectContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDataObjectContext)
}

func (s *TemplateExpressionContext) DOT() antlr.TerminalNode {
	return s.GetToken(TemplateParserDOT, 0)
}

func (s *TemplateExpressionContext) DataObjectColumn() IDataObjectColumnContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDataObjectColumnContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDataObjectColumnContext)
}

func (s *TemplateExpressionContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(TemplateParserLPAREN, 0)
}

func (s *TemplateExpressionContext) TemplateCondition() ITemplateConditionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITemplateConditionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITemplateConditionContext)
}

func (s *TemplateExpressionContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(TemplateParserRPAREN, 0)
}

func (s *TemplateExpressionContext) HASH_QUARTER() antlr.TerminalNode {
	return s.GetToken(TemplateParserHASH_QUARTER, 0)
}

func (s *TemplateExpressionContext) HASH_YEAR() antlr.TerminalNode {
	return s.GetToken(TemplateParserHASH_YEAR, 0)
}

func (s *TemplateExpressionContext) DOLLAR() antlr.TerminalNode {
	return s.GetToken(TemplateParserDOLLAR, 0)
}

func (s *TemplateExpressionContext) HASH() antlr.TerminalNode {
	return s.GetToken(TemplateParserHASH, 0)
}

func (s *TemplateExpressionContext) DOLLAR_HASH() antlr.TerminalNode {
	return s.GetToken(TemplateParserDOLLAR_HASH, 0)
}

func (s *TemplateExpressionContext) PickFirst() IPickFirstContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IPickFirstContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IPickFirstContext)
}

func (s *TemplateExpressionContext) DefaultValue() IDefaultValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDefaultValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDefaultValueContext)
}

func (s *TemplateExpressionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(TemplateParserSEMICOLON, 0)
}

func (s *TemplateExpressionContext) TILDA_TILDA() antlr.TerminalNode {
	return s.GetToken(TemplateParserTILDA_TILDA, 0)
}

func (s *TemplateExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TemplateExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *TemplateExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterTemplateExpression(s)
	}
}

func (s *TemplateExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitTemplateExpression(s)
	}
}

func (s *TemplateExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitTemplateExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) TemplateExpression() (localctx ITemplateExpressionContext) {
	localctx = NewTemplateExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 0, TemplateParserRULE_templateExpression)
	var _la int

	p.SetState(67)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 1, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(36)
			p.VariableNameExpression()
		}
		{
			p.SetState(37)
			p.Match(TemplateParserEOF)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(39)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&62) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(40)
			p.DataObject()
		}
		{
			p.SetState(41)
			p.Match(TemplateParserDOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(42)
			p.DataObjectColumn()
		}
		{
			p.SetState(43)
			p.Match(TemplateParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(44)
			p.TemplateCondition()
		}
		{
			p.SetState(45)
			p.Match(TemplateParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(46)
			p.Match(TemplateParserEOF)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 3:
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(48)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&30) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(49)
			p.DataObject()
		}
		{
			p.SetState(50)
			p.Match(TemplateParserDOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(51)
			p.DataObjectColumn()
		}
		{
			p.SetState(52)
			p.Match(TemplateParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(53)
			p.PickFirst()
		}
		p.SetState(56)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA {
			{
				p.SetState(54)
				_la = p.GetTokenStream().LA(1)

				if !(_la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA) {
					p.GetErrorHandler().RecoverInline(p)
				} else {
					p.GetErrorHandler().ReportMatch(p)
					p.Consume()
				}
			}
			{
				p.SetState(55)
				p.DefaultValue()
			}

		}
		{
			p.SetState(58)
			p.Match(TemplateParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(59)
			p.Match(TemplateParserEOF)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 4:
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(61)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&56) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(62)
			p.DataObject()
		}
		{
			p.SetState(63)
			p.Match(TemplateParserDOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(64)
			p.DataObjectColumn()
		}
		{
			p.SetState(65)
			p.Match(TemplateParserEOF)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case antlr.ATNInvalidAltNumber:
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

// IVariableNameExpressionContext is an interface to support dynamic dispatch.
type IVariableNameExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetVarName returns the varName token.
	GetVarName() antlr.Token

	// GetReportName returns the reportName token.
	GetReportName() antlr.Token

	// SetVarName sets the varName token.
	SetVarName(antlr.Token)

	// SetReportName sets the reportName token.
	SetReportName(antlr.Token)

	// Getter signatures
	AT_AT() antlr.TerminalNode
	HASH_AT() antlr.TerminalNode
	QUARTER_AT() antlr.TerminalNode
	YEAR_AT() antlr.TerminalNode
	AllIDENTIFIER() []antlr.TerminalNode
	IDENTIFIER(i int) antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	DefaultValue() IDefaultValueContext
	RPAREN() antlr.TerminalNode
	DOT() antlr.TerminalNode

	// IsVariableNameExpressionContext differentiates from other interfaces.
	IsVariableNameExpressionContext()
}

type VariableNameExpressionContext struct {
	antlr.BaseParserRuleContext
	parser     antlr.Parser
	varName    antlr.Token
	reportName antlr.Token
}

func NewEmptyVariableNameExpressionContext() *VariableNameExpressionContext {
	var p = new(VariableNameExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_variableNameExpression
	return p
}

func InitEmptyVariableNameExpressionContext(p *VariableNameExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_variableNameExpression
}

func (*VariableNameExpressionContext) IsVariableNameExpressionContext() {}

func NewVariableNameExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VariableNameExpressionContext {
	var p = new(VariableNameExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_variableNameExpression

	return p
}

func (s *VariableNameExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *VariableNameExpressionContext) GetVarName() antlr.Token { return s.varName }

func (s *VariableNameExpressionContext) GetReportName() antlr.Token { return s.reportName }

func (s *VariableNameExpressionContext) SetVarName(v antlr.Token) { s.varName = v }

func (s *VariableNameExpressionContext) SetReportName(v antlr.Token) { s.reportName = v }

func (s *VariableNameExpressionContext) AT_AT() antlr.TerminalNode {
	return s.GetToken(TemplateParserAT_AT, 0)
}

func (s *VariableNameExpressionContext) HASH_AT() antlr.TerminalNode {
	return s.GetToken(TemplateParserHASH_AT, 0)
}

func (s *VariableNameExpressionContext) QUARTER_AT() antlr.TerminalNode {
	return s.GetToken(TemplateParserQUARTER_AT, 0)
}

func (s *VariableNameExpressionContext) YEAR_AT() antlr.TerminalNode {
	return s.GetToken(TemplateParserYEAR_AT, 0)
}

func (s *VariableNameExpressionContext) AllIDENTIFIER() []antlr.TerminalNode {
	return s.GetTokens(TemplateParserIDENTIFIER)
}

func (s *VariableNameExpressionContext) IDENTIFIER(i int) antlr.TerminalNode {
	return s.GetToken(TemplateParserIDENTIFIER, i)
}

func (s *VariableNameExpressionContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(TemplateParserLPAREN, 0)
}

func (s *VariableNameExpressionContext) DefaultValue() IDefaultValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDefaultValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDefaultValueContext)
}

func (s *VariableNameExpressionContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(TemplateParserRPAREN, 0)
}

func (s *VariableNameExpressionContext) DOT() antlr.TerminalNode {
	return s.GetToken(TemplateParserDOT, 0)
}

func (s *VariableNameExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariableNameExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *VariableNameExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterVariableNameExpression(s)
	}
}

func (s *VariableNameExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitVariableNameExpression(s)
	}
}

func (s *VariableNameExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitVariableNameExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) VariableNameExpression() (localctx IVariableNameExpressionContext) {
	localctx = NewVariableNameExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 2, TemplateParserRULE_variableNameExpression)
	var _la int

	p.SetState(87)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 4, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(69)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&960) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(70)

			var _m = p.Match(TemplateParserIDENTIFIER)

			localctx.(*VariableNameExpressionContext).varName = _m
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(75)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == TemplateParserLPAREN {
			{
				p.SetState(71)
				p.Match(TemplateParserLPAREN)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(72)
				p.DefaultValue()
			}
			{
				p.SetState(73)
				p.Match(TemplateParserRPAREN)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(77)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&960) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(78)

			var _m = p.Match(TemplateParserIDENTIFIER)

			localctx.(*VariableNameExpressionContext).reportName = _m
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(79)
			p.Match(TemplateParserDOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(80)

			var _m = p.Match(TemplateParserIDENTIFIER)

			localctx.(*VariableNameExpressionContext).varName = _m
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		p.SetState(85)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == TemplateParserLPAREN {
			{
				p.SetState(81)
				p.Match(TemplateParserLPAREN)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(82)
				p.DefaultValue()
			}
			{
				p.SetState(83)
				p.Match(TemplateParserRPAREN)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		}

	case antlr.ATNInvalidAltNumber:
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

// ITemplateConditionContext is an interface to support dynamic dispatch.
type ITemplateConditionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsTemplateConditionContext differentiates from other interfaces.
	IsTemplateConditionContext()
}

type TemplateConditionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyTemplateConditionContext() *TemplateConditionContext {
	var p = new(TemplateConditionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_templateCondition
	return p
}

func InitEmptyTemplateConditionContext(p *TemplateConditionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_templateCondition
}

func (*TemplateConditionContext) IsTemplateConditionContext() {}

func NewTemplateConditionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *TemplateConditionContext {
	var p = new(TemplateConditionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_templateCondition

	return p
}

func (s *TemplateConditionContext) GetParser() antlr.Parser { return s.parser }

func (s *TemplateConditionContext) CopyAll(ctx *TemplateConditionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *TemplateConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TemplateConditionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type LookBackConditionContext struct {
	TemplateConditionContext
}

func NewLookBackConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LookBackConditionContext {
	var p = new(LookBackConditionContext)

	InitEmptyTemplateConditionContext(&p.TemplateConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*TemplateConditionContext))

	return p
}

func (s *LookBackConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LookBackConditionContext) LookBack() ILookBackContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILookBackContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILookBackContext)
}

func (s *LookBackConditionContext) TemplateCondition() ITemplateConditionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITemplateConditionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITemplateConditionContext)
}

func (s *LookBackConditionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(TemplateParserSEMICOLON, 0)
}

func (s *LookBackConditionContext) TILDA_TILDA() antlr.TerminalNode {
	return s.GetToken(TemplateParserTILDA_TILDA, 0)
}

func (s *LookBackConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterLookBackCondition(s)
	}
}

func (s *LookBackConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitLookBackCondition(s)
	}
}

func (s *LookBackConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitLookBackCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type DefaultValueConditionContext struct {
	TemplateConditionContext
}

func NewDefaultValueConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *DefaultValueConditionContext {
	var p = new(DefaultValueConditionContext)

	InitEmptyTemplateConditionContext(&p.TemplateConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*TemplateConditionContext))

	return p
}

func (s *DefaultValueConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DefaultValueConditionContext) DefaultValue() IDefaultValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IDefaultValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IDefaultValueContext)
}

func (s *DefaultValueConditionContext) TemplateCondition() ITemplateConditionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITemplateConditionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITemplateConditionContext)
}

func (s *DefaultValueConditionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(TemplateParserSEMICOLON, 0)
}

func (s *DefaultValueConditionContext) TILDA_TILDA() antlr.TerminalNode {
	return s.GetToken(TemplateParserTILDA_TILDA, 0)
}

func (s *DefaultValueConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterDefaultValueCondition(s)
	}
}

func (s *DefaultValueConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitDefaultValueCondition(s)
	}
}

func (s *DefaultValueConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitDefaultValueCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type FilterConditionContext struct {
	TemplateConditionContext
}

func NewFilterConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *FilterConditionContext {
	var p = new(FilterConditionContext)

	InitEmptyTemplateConditionContext(&p.TemplateConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*TemplateConditionContext))

	return p
}

func (s *FilterConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterConditionContext) Filter() IFilterContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFilterContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFilterContext)
}

func (s *FilterConditionContext) TemplateCondition() ITemplateConditionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITemplateConditionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITemplateConditionContext)
}

func (s *FilterConditionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(TemplateParserSEMICOLON, 0)
}

func (s *FilterConditionContext) TILDA_TILDA() antlr.TerminalNode {
	return s.GetToken(TemplateParserTILDA_TILDA, 0)
}

func (s *FilterConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterFilterCondition(s)
	}
}

func (s *FilterConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitFilterCondition(s)
	}
}

func (s *FilterConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitFilterCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type LookupDataConditionContext struct {
	TemplateConditionContext
}

func NewLookupDataConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LookupDataConditionContext {
	var p = new(LookupDataConditionContext)

	InitEmptyTemplateConditionContext(&p.TemplateConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*TemplateConditionContext))

	return p
}

func (s *LookupDataConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LookupDataConditionContext) LookupData() ILookupDataContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILookupDataContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILookupDataContext)
}

func (s *LookupDataConditionContext) TemplateCondition() ITemplateConditionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITemplateConditionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITemplateConditionContext)
}

func (s *LookupDataConditionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(TemplateParserSEMICOLON, 0)
}

func (s *LookupDataConditionContext) TILDA_TILDA() antlr.TerminalNode {
	return s.GetToken(TemplateParserTILDA_TILDA, 0)
}

func (s *LookupDataConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterLookupDataCondition(s)
	}
}

func (s *LookupDataConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitLookupDataCondition(s)
	}
}

func (s *LookupDataConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitLookupDataCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

type SubTotalConditionContext struct {
	TemplateConditionContext
}

func NewSubTotalConditionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SubTotalConditionContext {
	var p = new(SubTotalConditionContext)

	InitEmptyTemplateConditionContext(&p.TemplateConditionContext)
	p.parser = parser
	p.CopyAll(ctx.(*TemplateConditionContext))

	return p
}

func (s *SubTotalConditionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SubTotalConditionContext) SubTotal() ISubTotalContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISubTotalContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISubTotalContext)
}

func (s *SubTotalConditionContext) TemplateCondition() ITemplateConditionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITemplateConditionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITemplateConditionContext)
}

func (s *SubTotalConditionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(TemplateParserSEMICOLON, 0)
}

func (s *SubTotalConditionContext) TILDA_TILDA() antlr.TerminalNode {
	return s.GetToken(TemplateParserTILDA_TILDA, 0)
}

func (s *SubTotalConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterSubTotalCondition(s)
	}
}

func (s *SubTotalConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitSubTotalCondition(s)
	}
}

func (s *SubTotalConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitSubTotalCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) TemplateCondition() (localctx ITemplateConditionContext) {
	localctx = NewTemplateConditionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 4, TemplateParserRULE_templateCondition)
	var _la int

	p.SetState(114)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case TemplateParserSUBTOTAL:
		localctx = NewSubTotalConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(89)
			p.SubTotal()
		}
		p.SetState(92)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA {
			{
				p.SetState(90)
				_la = p.GetTokenStream().LA(1)

				if !(_la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA) {
					p.GetErrorHandler().RecoverInline(p)
				} else {
					p.GetErrorHandler().ReportMatch(p)
					p.Consume()
				}
			}
			{
				p.SetState(91)
				p.TemplateCondition()
			}

		}

	case TemplateParserLOOKUP_DATA:
		localctx = NewLookupDataConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(94)
			p.LookupData()
		}
		p.SetState(97)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA {
			{
				p.SetState(95)
				_la = p.GetTokenStream().LA(1)

				if !(_la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA) {
					p.GetErrorHandler().RecoverInline(p)
				} else {
					p.GetErrorHandler().ReportMatch(p)
					p.Consume()
				}
			}
			{
				p.SetState(96)
				p.TemplateCondition()
			}

		}

	case TemplateParserFILTER:
		localctx = NewFilterConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(99)
			p.Filter()
		}
		p.SetState(102)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA {
			{
				p.SetState(100)
				_la = p.GetTokenStream().LA(1)

				if !(_la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA) {
					p.GetErrorHandler().RecoverInline(p)
				} else {
					p.GetErrorHandler().ReportMatch(p)
					p.Consume()
				}
			}
			{
				p.SetState(101)
				p.TemplateCondition()
			}

		}

	case TemplateParserLOOK_BACK:
		localctx = NewLookBackConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(104)
			p.LookBack()
		}
		p.SetState(107)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA {
			{
				p.SetState(105)
				_la = p.GetTokenStream().LA(1)

				if !(_la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA) {
					p.GetErrorHandler().RecoverInline(p)
				} else {
					p.GetErrorHandler().ReportMatch(p)
					p.Consume()
				}
			}
			{
				p.SetState(106)
				p.TemplateCondition()
			}

		}

	case TemplateParserDEFAULT_VALUE:
		localctx = NewDefaultValueConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 5)
		{
			p.SetState(109)
			p.DefaultValue()
		}
		p.SetState(112)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA {
			{
				p.SetState(110)
				_la = p.GetTokenStream().LA(1)

				if !(_la == TemplateParserSEMICOLON || _la == TemplateParserTILDA_TILDA) {
					p.GetErrorHandler().RecoverInline(p)
				} else {
					p.GetErrorHandler().ReportMatch(p)
					p.Consume()
				}
			}
			{
				p.SetState(111)
				p.TemplateCondition()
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

// IDataObjectContext is an interface to support dynamic dispatch.
type IDataObjectContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	IDENTIFIER() antlr.TerminalNode

	// IsDataObjectContext differentiates from other interfaces.
	IsDataObjectContext()
}

type DataObjectContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyDataObjectContext() *DataObjectContext {
	var p = new(DataObjectContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_dataObject
	return p
}

func InitEmptyDataObjectContext(p *DataObjectContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_dataObject
}

func (*DataObjectContext) IsDataObjectContext() {}

func NewDataObjectContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DataObjectContext {
	var p = new(DataObjectContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_dataObject

	return p
}

func (s *DataObjectContext) GetParser() antlr.Parser { return s.parser }

func (s *DataObjectContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(TemplateParserIDENTIFIER, 0)
}

func (s *DataObjectContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DataObjectContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DataObjectContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterDataObject(s)
	}
}

func (s *DataObjectContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitDataObject(s)
	}
}

func (s *DataObjectContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitDataObject(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) DataObject() (localctx IDataObjectContext) {
	localctx = NewDataObjectContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 6, TemplateParserRULE_dataObject)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(116)
		p.Match(TemplateParserIDENTIFIER)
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

// IDataObjectColumnContext is an interface to support dynamic dispatch.
type IDataObjectColumnContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	IDENTIFIER() antlr.TerminalNode

	// IsDataObjectColumnContext differentiates from other interfaces.
	IsDataObjectColumnContext()
}

type DataObjectColumnContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyDataObjectColumnContext() *DataObjectColumnContext {
	var p = new(DataObjectColumnContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_dataObjectColumn
	return p
}

func InitEmptyDataObjectColumnContext(p *DataObjectColumnContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_dataObjectColumn
}

func (*DataObjectColumnContext) IsDataObjectColumnContext() {}

func NewDataObjectColumnContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DataObjectColumnContext {
	var p = new(DataObjectColumnContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_dataObjectColumn

	return p
}

func (s *DataObjectColumnContext) GetParser() antlr.Parser { return s.parser }

func (s *DataObjectColumnContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(TemplateParserIDENTIFIER, 0)
}

func (s *DataObjectColumnContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DataObjectColumnContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DataObjectColumnContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterDataObjectColumn(s)
	}
}

func (s *DataObjectColumnContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitDataObjectColumn(s)
	}
}

func (s *DataObjectColumnContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitDataObjectColumn(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) DataObjectColumn() (localctx IDataObjectColumnContext) {
	localctx = NewDataObjectColumnContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 8, TemplateParserRULE_dataObjectColumn)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(118)
		p.Match(TemplateParserIDENTIFIER)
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

// ISubTotalContext is an interface to support dynamic dispatch.
type ISubTotalContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	SUBTOTAL() antlr.TerminalNode
	ROWS_AFTER() antlr.TerminalNode
	EQUAL() antlr.TerminalNode
	RowsAfter() IRowsAfterContext

	// IsSubTotalContext differentiates from other interfaces.
	IsSubTotalContext()
}

type SubTotalContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptySubTotalContext() *SubTotalContext {
	var p = new(SubTotalContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_subTotal
	return p
}

func InitEmptySubTotalContext(p *SubTotalContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_subTotal
}

func (*SubTotalContext) IsSubTotalContext() {}

func NewSubTotalContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *SubTotalContext {
	var p = new(SubTotalContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_subTotal

	return p
}

func (s *SubTotalContext) GetParser() antlr.Parser { return s.parser }

func (s *SubTotalContext) SUBTOTAL() antlr.TerminalNode {
	return s.GetToken(TemplateParserSUBTOTAL, 0)
}

func (s *SubTotalContext) ROWS_AFTER() antlr.TerminalNode {
	return s.GetToken(TemplateParserROWS_AFTER, 0)
}

func (s *SubTotalContext) EQUAL() antlr.TerminalNode {
	return s.GetToken(TemplateParserEQUAL, 0)
}

func (s *SubTotalContext) RowsAfter() IRowsAfterContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IRowsAfterContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IRowsAfterContext)
}

func (s *SubTotalContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SubTotalContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *SubTotalContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterSubTotal(s)
	}
}

func (s *SubTotalContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitSubTotal(s)
	}
}

func (s *SubTotalContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitSubTotal(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) SubTotal() (localctx ISubTotalContext) {
	localctx = NewSubTotalContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 10, TemplateParserRULE_subTotal)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(120)
		p.Match(TemplateParserSUBTOTAL)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(121)
		p.Match(TemplateParserROWS_AFTER)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(122)
		p.Match(TemplateParserEQUAL)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(123)
		p.RowsAfter()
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

// IRowsAfterContext is an interface to support dynamic dispatch.
type IRowsAfterContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	NUMBER() antlr.TerminalNode

	// IsRowsAfterContext differentiates from other interfaces.
	IsRowsAfterContext()
}

type RowsAfterContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyRowsAfterContext() *RowsAfterContext {
	var p = new(RowsAfterContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_rowsAfter
	return p
}

func InitEmptyRowsAfterContext(p *RowsAfterContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_rowsAfter
}

func (*RowsAfterContext) IsRowsAfterContext() {}

func NewRowsAfterContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *RowsAfterContext {
	var p = new(RowsAfterContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_rowsAfter

	return p
}

func (s *RowsAfterContext) GetParser() antlr.Parser { return s.parser }

func (s *RowsAfterContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(TemplateParserNUMBER, 0)
}

func (s *RowsAfterContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RowsAfterContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *RowsAfterContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterRowsAfter(s)
	}
}

func (s *RowsAfterContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitRowsAfter(s)
	}
}

func (s *RowsAfterContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitRowsAfter(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) RowsAfter() (localctx IRowsAfterContext) {
	localctx = NewRowsAfterContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 12, TemplateParserRULE_rowsAfter)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(125)
		p.Match(TemplateParserNUMBER)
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

// IFilterContext is an interface to support dynamic dispatch.
type IFilterContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	FILTER() antlr.TerminalNode
	AllFilterValues() []IFilterValuesContext
	FilterValues(i int) IFilterValuesContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode
	AllTILDA_EXCLAIMATION() []antlr.TerminalNode
	TILDA_EXCLAIMATION(i int) antlr.TerminalNode

	// IsFilterContext differentiates from other interfaces.
	IsFilterContext()
}

type FilterContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFilterContext() *FilterContext {
	var p = new(FilterContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filter
	return p
}

func InitEmptyFilterContext(p *FilterContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filter
}

func (*FilterContext) IsFilterContext() {}

func NewFilterContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterContext {
	var p = new(FilterContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_filter

	return p
}

func (s *FilterContext) GetParser() antlr.Parser { return s.parser }

func (s *FilterContext) FILTER() antlr.TerminalNode {
	return s.GetToken(TemplateParserFILTER, 0)
}

func (s *FilterContext) AllFilterValues() []IFilterValuesContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IFilterValuesContext); ok {
			len++
		}
	}

	tst := make([]IFilterValuesContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IFilterValuesContext); ok {
			tst[i] = t.(IFilterValuesContext)
			i++
		}
	}

	return tst
}

func (s *FilterContext) FilterValues(i int) IFilterValuesContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFilterValuesContext); ok {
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

	return t.(IFilterValuesContext)
}

func (s *FilterContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(TemplateParserCOMMA)
}

func (s *FilterContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(TemplateParserCOMMA, i)
}

func (s *FilterContext) AllTILDA_EXCLAIMATION() []antlr.TerminalNode {
	return s.GetTokens(TemplateParserTILDA_EXCLAIMATION)
}

func (s *FilterContext) TILDA_EXCLAIMATION(i int) antlr.TerminalNode {
	return s.GetToken(TemplateParserTILDA_EXCLAIMATION, i)
}

func (s *FilterContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterFilter(s)
	}
}

func (s *FilterContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitFilter(s)
	}
}

func (s *FilterContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitFilter(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) Filter() (localctx IFilterContext) {
	localctx = NewFilterContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 14, TemplateParserRULE_filter)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(127)
		p.Match(TemplateParserFILTER)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(128)
		p.FilterValues()
	}
	p.SetState(133)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == TemplateParserCOMMA || _la == TemplateParserTILDA_EXCLAIMATION {
		{
			p.SetState(129)
			_la = p.GetTokenStream().LA(1)

			if !(_la == TemplateParserCOMMA || _la == TemplateParserTILDA_EXCLAIMATION) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(130)
			p.FilterValues()
		}

		p.SetState(135)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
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

// IFilterValuesContext is an interface to support dynamic dispatch.
type IFilterValuesContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	FilterCol() IFilterColContext
	FilterColValue() IFilterColValueContext
	EQUAL() antlr.TerminalNode
	NOT_EQUAL() antlr.TerminalNode
	IN() antlr.TerminalNode
	FilterInColValue() IFilterInColValueContext
	NOT() antlr.TerminalNode

	// IsFilterValuesContext differentiates from other interfaces.
	IsFilterValuesContext()
}

type FilterValuesContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFilterValuesContext() *FilterValuesContext {
	var p = new(FilterValuesContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filterValues
	return p
}

func InitEmptyFilterValuesContext(p *FilterValuesContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filterValues
}

func (*FilterValuesContext) IsFilterValuesContext() {}

func NewFilterValuesContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterValuesContext {
	var p = new(FilterValuesContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_filterValues

	return p
}

func (s *FilterValuesContext) GetParser() antlr.Parser { return s.parser }

func (s *FilterValuesContext) FilterCol() IFilterColContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFilterColContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFilterColContext)
}

func (s *FilterValuesContext) FilterColValue() IFilterColValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFilterColValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFilterColValueContext)
}

func (s *FilterValuesContext) EQUAL() antlr.TerminalNode {
	return s.GetToken(TemplateParserEQUAL, 0)
}

func (s *FilterValuesContext) NOT_EQUAL() antlr.TerminalNode {
	return s.GetToken(TemplateParserNOT_EQUAL, 0)
}

func (s *FilterValuesContext) IN() antlr.TerminalNode {
	return s.GetToken(TemplateParserIN, 0)
}

func (s *FilterValuesContext) FilterInColValue() IFilterInColValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFilterInColValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IFilterInColValueContext)
}

func (s *FilterValuesContext) NOT() antlr.TerminalNode {
	return s.GetToken(TemplateParserNOT, 0)
}

func (s *FilterValuesContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterValuesContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterValuesContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterFilterValues(s)
	}
}

func (s *FilterValuesContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitFilterValues(s)
	}
}

func (s *FilterValuesContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitFilterValues(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) FilterValues() (localctx IFilterValuesContext) {
	localctx = NewFilterValuesContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 16, TemplateParserRULE_filterValues)
	var _la int

	p.SetState(147)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 13, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(136)
			p.FilterCol()
		}
		{
			p.SetState(137)
			_la = p.GetTokenStream().LA(1)

			if !(_la == TemplateParserEQUAL || _la == TemplateParserNOT_EQUAL) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(138)
			p.FilterColValue()
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(140)
			p.FilterCol()
		}
		p.SetState(142)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == TemplateParserNOT {
			{
				p.SetState(141)
				p.Match(TemplateParserNOT)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		}
		{
			p.SetState(144)
			p.Match(TemplateParserIN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(145)
			p.FilterInColValue()
		}

	case antlr.ATNInvalidAltNumber:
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

// IFilterColContext is an interface to support dynamic dispatch.
type IFilterColContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	IDENTIFIER() antlr.TerminalNode

	// IsFilterColContext differentiates from other interfaces.
	IsFilterColContext()
}

type FilterColContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFilterColContext() *FilterColContext {
	var p = new(FilterColContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filterCol
	return p
}

func InitEmptyFilterColContext(p *FilterColContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filterCol
}

func (*FilterColContext) IsFilterColContext() {}

func NewFilterColContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterColContext {
	var p = new(FilterColContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_filterCol

	return p
}

func (s *FilterColContext) GetParser() antlr.Parser { return s.parser }

func (s *FilterColContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(TemplateParserIDENTIFIER, 0)
}

func (s *FilterColContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterColContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterColContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterFilterCol(s)
	}
}

func (s *FilterColContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitFilterCol(s)
	}
}

func (s *FilterColContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitFilterCol(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) FilterCol() (localctx IFilterColContext) {
	localctx = NewFilterColContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 18, TemplateParserRULE_filterCol)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(149)
		p.Match(TemplateParserIDENTIFIER)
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

// IFilterColValueContext is an interface to support dynamic dispatch.
type IFilterColValueContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	STRING() antlr.TerminalNode

	// IsFilterColValueContext differentiates from other interfaces.
	IsFilterColValueContext()
}

type FilterColValueContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFilterColValueContext() *FilterColValueContext {
	var p = new(FilterColValueContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filterColValue
	return p
}

func InitEmptyFilterColValueContext(p *FilterColValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filterColValue
}

func (*FilterColValueContext) IsFilterColValueContext() {}

func NewFilterColValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterColValueContext {
	var p = new(FilterColValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_filterColValue

	return p
}

func (s *FilterColValueContext) GetParser() antlr.Parser { return s.parser }

func (s *FilterColValueContext) STRING() antlr.TerminalNode {
	return s.GetToken(TemplateParserSTRING, 0)
}

func (s *FilterColValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterColValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterColValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterFilterColValue(s)
	}
}

func (s *FilterColValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitFilterColValue(s)
	}
}

func (s *FilterColValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitFilterColValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) FilterColValue() (localctx IFilterColValueContext) {
	localctx = NewFilterColValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 20, TemplateParserRULE_filterColValue)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(151)
		p.Match(TemplateParserSTRING)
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

// IFilterInColValueContext is an interface to support dynamic dispatch.
type IFilterInColValueContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Get_filterColListValue returns the _filterColListValue rule contexts.
	Get_filterColListValue() IFilterColListValueContext

	// Set_filterColListValue sets the _filterColListValue rule contexts.
	Set_filterColListValue(IFilterColListValueContext)

	// GetFilterValueList returns the filterValueList rule context list.
	GetFilterValueList() []IFilterColListValueContext

	// SetFilterValueList sets the filterValueList rule context list.
	SetFilterValueList([]IFilterColListValueContext)

	// Getter signatures
	LBRACKET() antlr.TerminalNode
	RBRACKET() antlr.TerminalNode
	AllFilterColListValue() []IFilterColListValueContext
	FilterColListValue(i int) IFilterColListValueContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode
	AllTILDA_EXCLAIMATION() []antlr.TerminalNode
	TILDA_EXCLAIMATION(i int) antlr.TerminalNode

	// IsFilterInColValueContext differentiates from other interfaces.
	IsFilterInColValueContext()
}

type FilterInColValueContext struct {
	antlr.BaseParserRuleContext
	parser              antlr.Parser
	_filterColListValue IFilterColListValueContext
	filterValueList     []IFilterColListValueContext
}

func NewEmptyFilterInColValueContext() *FilterInColValueContext {
	var p = new(FilterInColValueContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filterInColValue
	return p
}

func InitEmptyFilterInColValueContext(p *FilterInColValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filterInColValue
}

func (*FilterInColValueContext) IsFilterInColValueContext() {}

func NewFilterInColValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterInColValueContext {
	var p = new(FilterInColValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_filterInColValue

	return p
}

func (s *FilterInColValueContext) GetParser() antlr.Parser { return s.parser }

func (s *FilterInColValueContext) Get_filterColListValue() IFilterColListValueContext {
	return s._filterColListValue
}

func (s *FilterInColValueContext) Set_filterColListValue(v IFilterColListValueContext) {
	s._filterColListValue = v
}

func (s *FilterInColValueContext) GetFilterValueList() []IFilterColListValueContext {
	return s.filterValueList
}

func (s *FilterInColValueContext) SetFilterValueList(v []IFilterColListValueContext) {
	s.filterValueList = v
}

func (s *FilterInColValueContext) LBRACKET() antlr.TerminalNode {
	return s.GetToken(TemplateParserLBRACKET, 0)
}

func (s *FilterInColValueContext) RBRACKET() antlr.TerminalNode {
	return s.GetToken(TemplateParserRBRACKET, 0)
}

func (s *FilterInColValueContext) AllFilterColListValue() []IFilterColListValueContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IFilterColListValueContext); ok {
			len++
		}
	}

	tst := make([]IFilterColListValueContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IFilterColListValueContext); ok {
			tst[i] = t.(IFilterColListValueContext)
			i++
		}
	}

	return tst
}

func (s *FilterInColValueContext) FilterColListValue(i int) IFilterColListValueContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFilterColListValueContext); ok {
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

	return t.(IFilterColListValueContext)
}

func (s *FilterInColValueContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(TemplateParserCOMMA)
}

func (s *FilterInColValueContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(TemplateParserCOMMA, i)
}

func (s *FilterInColValueContext) AllTILDA_EXCLAIMATION() []antlr.TerminalNode {
	return s.GetTokens(TemplateParserTILDA_EXCLAIMATION)
}

func (s *FilterInColValueContext) TILDA_EXCLAIMATION(i int) antlr.TerminalNode {
	return s.GetToken(TemplateParserTILDA_EXCLAIMATION, i)
}

func (s *FilterInColValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterInColValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterInColValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterFilterInColValue(s)
	}
}

func (s *FilterInColValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitFilterInColValue(s)
	}
}

func (s *FilterInColValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitFilterInColValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) FilterInColValue() (localctx IFilterInColValueContext) {
	localctx = NewFilterInColValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 22, TemplateParserRULE_filterInColValue)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(153)
		p.Match(TemplateParserLBRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(154)

		var _x = p.FilterColListValue()

		localctx.(*FilterInColValueContext)._filterColListValue = _x
	}
	localctx.(*FilterInColValueContext).filterValueList = append(localctx.(*FilterInColValueContext).filterValueList, localctx.(*FilterInColValueContext)._filterColListValue)
	p.SetState(159)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == TemplateParserCOMMA || _la == TemplateParserTILDA_EXCLAIMATION {
		{
			p.SetState(155)
			_la = p.GetTokenStream().LA(1)

			if !(_la == TemplateParserCOMMA || _la == TemplateParserTILDA_EXCLAIMATION) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(156)

			var _x = p.FilterColListValue()

			localctx.(*FilterInColValueContext)._filterColListValue = _x
		}
		localctx.(*FilterInColValueContext).filterValueList = append(localctx.(*FilterInColValueContext).filterValueList, localctx.(*FilterInColValueContext)._filterColListValue)

		p.SetState(161)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(162)
		p.Match(TemplateParserRBRACKET)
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

// IFilterColListValueContext is an interface to support dynamic dispatch.
type IFilterColListValueContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	STRING() antlr.TerminalNode

	// IsFilterColListValueContext differentiates from other interfaces.
	IsFilterColListValueContext()
}

type FilterColListValueContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyFilterColListValueContext() *FilterColListValueContext {
	var p = new(FilterColListValueContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filterColListValue
	return p
}

func InitEmptyFilterColListValueContext(p *FilterColListValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_filterColListValue
}

func (*FilterColListValueContext) IsFilterColListValueContext() {}

func NewFilterColListValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterColListValueContext {
	var p = new(FilterColListValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_filterColListValue

	return p
}

func (s *FilterColListValueContext) GetParser() antlr.Parser { return s.parser }

func (s *FilterColListValueContext) STRING() antlr.TerminalNode {
	return s.GetToken(TemplateParserSTRING, 0)
}

func (s *FilterColListValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterColListValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterColListValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterFilterColListValue(s)
	}
}

func (s *FilterColListValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitFilterColListValue(s)
	}
}

func (s *FilterColListValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitFilterColListValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) FilterColListValue() (localctx IFilterColListValueContext) {
	localctx = NewFilterColListValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 24, TemplateParserRULE_filterColListValue)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(164)
		p.Match(TemplateParserSTRING)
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

// ILookupDataContext is an interface to support dynamic dispatch.
type ILookupDataContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	LOOKUP_DATA() antlr.TerminalNode
	AllFilterValues() []IFilterValuesContext
	FilterValues(i int) IFilterValuesContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode
	AllTILDA_EXCLAIMATION() []antlr.TerminalNode
	TILDA_EXCLAIMATION(i int) antlr.TerminalNode

	// IsLookupDataContext differentiates from other interfaces.
	IsLookupDataContext()
}

type LookupDataContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLookupDataContext() *LookupDataContext {
	var p = new(LookupDataContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_lookupData
	return p
}

func InitEmptyLookupDataContext(p *LookupDataContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_lookupData
}

func (*LookupDataContext) IsLookupDataContext() {}

func NewLookupDataContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LookupDataContext {
	var p = new(LookupDataContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_lookupData

	return p
}

func (s *LookupDataContext) GetParser() antlr.Parser { return s.parser }

func (s *LookupDataContext) LOOKUP_DATA() antlr.TerminalNode {
	return s.GetToken(TemplateParserLOOKUP_DATA, 0)
}

func (s *LookupDataContext) AllFilterValues() []IFilterValuesContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IFilterValuesContext); ok {
			len++
		}
	}

	tst := make([]IFilterValuesContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IFilterValuesContext); ok {
			tst[i] = t.(IFilterValuesContext)
			i++
		}
	}

	return tst
}

func (s *LookupDataContext) FilterValues(i int) IFilterValuesContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IFilterValuesContext); ok {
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

	return t.(IFilterValuesContext)
}

func (s *LookupDataContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(TemplateParserCOMMA)
}

func (s *LookupDataContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(TemplateParserCOMMA, i)
}

func (s *LookupDataContext) AllTILDA_EXCLAIMATION() []antlr.TerminalNode {
	return s.GetTokens(TemplateParserTILDA_EXCLAIMATION)
}

func (s *LookupDataContext) TILDA_EXCLAIMATION(i int) antlr.TerminalNode {
	return s.GetToken(TemplateParserTILDA_EXCLAIMATION, i)
}

func (s *LookupDataContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LookupDataContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LookupDataContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterLookupData(s)
	}
}

func (s *LookupDataContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitLookupData(s)
	}
}

func (s *LookupDataContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitLookupData(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) LookupData() (localctx ILookupDataContext) {
	localctx = NewLookupDataContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 26, TemplateParserRULE_lookupData)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(166)
		p.Match(TemplateParserLOOKUP_DATA)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(167)
		p.FilterValues()
	}
	p.SetState(172)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == TemplateParserCOMMA || _la == TemplateParserTILDA_EXCLAIMATION {
		{
			p.SetState(168)
			_la = p.GetTokenStream().LA(1)

			if !(_la == TemplateParserCOMMA || _la == TemplateParserTILDA_EXCLAIMATION) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(169)
			p.FilterValues()
		}

		p.SetState(174)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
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

// ILookBackContext is an interface to support dynamic dispatch.
type ILookBackContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	LOOK_BACK() antlr.TerminalNode
	EQUAL() antlr.TerminalNode
	LookupBackValue() ILookupBackValueContext

	// IsLookBackContext differentiates from other interfaces.
	IsLookBackContext()
}

type LookBackContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLookBackContext() *LookBackContext {
	var p = new(LookBackContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_lookBack
	return p
}

func InitEmptyLookBackContext(p *LookBackContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_lookBack
}

func (*LookBackContext) IsLookBackContext() {}

func NewLookBackContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LookBackContext {
	var p = new(LookBackContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_lookBack

	return p
}

func (s *LookBackContext) GetParser() antlr.Parser { return s.parser }

func (s *LookBackContext) LOOK_BACK() antlr.TerminalNode {
	return s.GetToken(TemplateParserLOOK_BACK, 0)
}

func (s *LookBackContext) EQUAL() antlr.TerminalNode {
	return s.GetToken(TemplateParserEQUAL, 0)
}

func (s *LookBackContext) LookupBackValue() ILookupBackValueContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILookupBackValueContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILookupBackValueContext)
}

func (s *LookBackContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LookBackContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LookBackContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterLookBack(s)
	}
}

func (s *LookBackContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitLookBack(s)
	}
}

func (s *LookBackContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitLookBack(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) LookBack() (localctx ILookBackContext) {
	localctx = NewLookBackContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 28, TemplateParserRULE_lookBack)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(175)
		p.Match(TemplateParserLOOK_BACK)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(176)
		p.Match(TemplateParserEQUAL)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(177)
		p.LookupBackValue()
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

// ILookupBackValueContext is an interface to support dynamic dispatch.
type ILookupBackValueContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	NUMBER() antlr.TerminalNode

	// IsLookupBackValueContext differentiates from other interfaces.
	IsLookupBackValueContext()
}

type LookupBackValueContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLookupBackValueContext() *LookupBackValueContext {
	var p = new(LookupBackValueContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_lookupBackValue
	return p
}

func InitEmptyLookupBackValueContext(p *LookupBackValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_lookupBackValue
}

func (*LookupBackValueContext) IsLookupBackValueContext() {}

func NewLookupBackValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LookupBackValueContext {
	var p = new(LookupBackValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_lookupBackValue

	return p
}

func (s *LookupBackValueContext) GetParser() antlr.Parser { return s.parser }

func (s *LookupBackValueContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(TemplateParserNUMBER, 0)
}

func (s *LookupBackValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LookupBackValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LookupBackValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterLookupBackValue(s)
	}
}

func (s *LookupBackValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitLookupBackValue(s)
	}
}

func (s *LookupBackValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitLookupBackValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) LookupBackValue() (localctx ILookupBackValueContext) {
	localctx = NewLookupBackValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 30, TemplateParserRULE_lookupBackValue)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(179)
		p.Match(TemplateParserNUMBER)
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

// IPickFirstContext is an interface to support dynamic dispatch.
type IPickFirstContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	PICK_FIRST() antlr.TerminalNode

	// IsPickFirstContext differentiates from other interfaces.
	IsPickFirstContext()
}

type PickFirstContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyPickFirstContext() *PickFirstContext {
	var p = new(PickFirstContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_pickFirst
	return p
}

func InitEmptyPickFirstContext(p *PickFirstContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_pickFirst
}

func (*PickFirstContext) IsPickFirstContext() {}

func NewPickFirstContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *PickFirstContext {
	var p = new(PickFirstContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_pickFirst

	return p
}

func (s *PickFirstContext) GetParser() antlr.Parser { return s.parser }

func (s *PickFirstContext) PICK_FIRST() antlr.TerminalNode {
	return s.GetToken(TemplateParserPICK_FIRST, 0)
}

func (s *PickFirstContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PickFirstContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *PickFirstContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterPickFirst(s)
	}
}

func (s *PickFirstContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitPickFirst(s)
	}
}

func (s *PickFirstContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitPickFirst(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) PickFirst() (localctx IPickFirstContext) {
	localctx = NewPickFirstContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 32, TemplateParserRULE_pickFirst)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(181)
		p.Match(TemplateParserPICK_FIRST)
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

// IDefaultValueContext is an interface to support dynamic dispatch.
type IDefaultValueContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetValue returns the value token.
	GetValue() antlr.Token

	// GetDataType returns the dataType token.
	GetDataType() antlr.Token

	// SetValue sets the value token.
	SetValue(antlr.Token)

	// SetDataType sets the dataType token.
	SetDataType(antlr.Token)

	// Getter signatures
	DEFAULT_VALUE() antlr.TerminalNode
	STRING() antlr.TerminalNode
	COMMA() antlr.TerminalNode
	TILDA_EXCLAIMATION() antlr.TerminalNode
	INT() antlr.TerminalNode
	STR() antlr.TerminalNode
	DEC() antlr.TerminalNode

	// IsDefaultValueContext differentiates from other interfaces.
	IsDefaultValueContext()
}

type DefaultValueContext struct {
	antlr.BaseParserRuleContext
	parser   antlr.Parser
	value    antlr.Token
	dataType antlr.Token
}

func NewEmptyDefaultValueContext() *DefaultValueContext {
	var p = new(DefaultValueContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_defaultValue
	return p
}

func InitEmptyDefaultValueContext(p *DefaultValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = TemplateParserRULE_defaultValue
}

func (*DefaultValueContext) IsDefaultValueContext() {}

func NewDefaultValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DefaultValueContext {
	var p = new(DefaultValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = TemplateParserRULE_defaultValue

	return p
}

func (s *DefaultValueContext) GetParser() antlr.Parser { return s.parser }

func (s *DefaultValueContext) GetValue() antlr.Token { return s.value }

func (s *DefaultValueContext) GetDataType() antlr.Token { return s.dataType }

func (s *DefaultValueContext) SetValue(v antlr.Token) { s.value = v }

func (s *DefaultValueContext) SetDataType(v antlr.Token) { s.dataType = v }

func (s *DefaultValueContext) DEFAULT_VALUE() antlr.TerminalNode {
	return s.GetToken(TemplateParserDEFAULT_VALUE, 0)
}

func (s *DefaultValueContext) STRING() antlr.TerminalNode {
	return s.GetToken(TemplateParserSTRING, 0)
}

func (s *DefaultValueContext) COMMA() antlr.TerminalNode {
	return s.GetToken(TemplateParserCOMMA, 0)
}

func (s *DefaultValueContext) TILDA_EXCLAIMATION() antlr.TerminalNode {
	return s.GetToken(TemplateParserTILDA_EXCLAIMATION, 0)
}

func (s *DefaultValueContext) INT() antlr.TerminalNode {
	return s.GetToken(TemplateParserINT, 0)
}

func (s *DefaultValueContext) STR() antlr.TerminalNode {
	return s.GetToken(TemplateParserSTR, 0)
}

func (s *DefaultValueContext) DEC() antlr.TerminalNode {
	return s.GetToken(TemplateParserDEC, 0)
}

func (s *DefaultValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DefaultValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DefaultValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.EnterDefaultValue(s)
	}
}

func (s *DefaultValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(TemplateParserListener); ok {
		listenerT.ExitDefaultValue(s)
	}
}

func (s *DefaultValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case TemplateParserVisitor:
		return t.VisitDefaultValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *TemplateParser) DefaultValue() (localctx IDefaultValueContext) {
	localctx = NewDefaultValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 34, TemplateParserRULE_defaultValue)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(183)
		p.Match(TemplateParserDEFAULT_VALUE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(184)

		var _m = p.Match(TemplateParserSTRING)

		localctx.(*DefaultValueContext).value = _m
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(185)
		_la = p.GetTokenStream().LA(1)

		if !(_la == TemplateParserCOMMA || _la == TemplateParserTILDA_EXCLAIMATION) {
			p.GetErrorHandler().RecoverInline(p)
		} else {
			p.GetErrorHandler().ReportMatch(p)
			p.Consume()
		}
	}
	{
		p.SetState(186)

		var _lt = p.GetTokenStream().LT(1)

		localctx.(*DefaultValueContext).dataType = _lt

		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&15032385536) != 0) {
			var _ri = p.GetErrorHandler().RecoverInline(p)

			localctx.(*DefaultValueContext).dataType = _ri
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
