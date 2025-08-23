// Code generated from VariableParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package variable // VariableParser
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

type VariableParser struct {
	*antlr.BaseParser
}

var VariableParserParserStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func variableparserParserInit() {
	staticData := &VariableParserParserStaticData
	staticData.LiteralNames = []string{
		"", "'||'", "'if'", "'else'", "'and'", "'or'", "'!'", "'?'", "'@@'",
		"'#@'", "'Q@'", "'Y@'", "'Q#'", "'Y#'", "'$$'", "'##'", "'{'", "'}'",
		"'.'", "'='", "'=='", "'!='", "'>'", "'>='", "'<'", "'<='", "','", "'''",
		"';'", "'in'", "'not'", "'('", "')'", "'+'", "'-'", "'*'", "'/'", "'subTotal'",
		"'rowsAfter'", "'filter'", "'lookupData'", "'pickFirst'", "'lookBack'",
		"'defaultValue'", "'int'", "'string'", "'decimal'",
	}
	staticData.SymbolicNames = []string{
		"", "CONCAT", "IF", "ELSE", "AND", "OR", "NOT_L", "QUESTION", "AT_AT",
		"AT_HASH", "AT_QUARTER", "AT_YEAR", "HASH_QUARTER", "HASH_YEAR", "DOLLAR",
		"HASH", "LPAREN", "RPAREN", "DOT", "EQUAL", "EQUAL_TO", "NOT_EQUAL",
		"GT", "GTE", "LT", "LTE", "COMMA", "QUOTE", "SEMICOLON", "IN", "NOT",
		"LBRACKET", "RBRACKET", "PLUS", "MINUS", "MULTIPLY", "DIVIDE", "SUBTOTAL",
		"ROWS_AFTER", "FILTER", "LOOKUP_DATA", "PICK_FIRST", "LOOK_BACK", "DEFAULT_VALUE",
		"INT", "STR", "DEC", "WS", "LINE_COMMENT", "COMMENT", "STRING", "DECIMAL_VALUE",
		"NUMBER", "IDENTIFIER",
	}
	staticData.RuleNames = []string{
		"reportVariableExpression", "expression", "conditionalExpression", "ifExpression",
		"elseExpression", "logicalExpression", "valueExpression", "literalExpression",
		"variableNameExpression", "userInputExpression", "templateExpression",
		"templateCondition", "dataObject", "dataObjectColumn", "lookupData",
		"filterValues", "filterCol", "filterColValue", "filterInColValue", "filterColListValue",
		"lookBack", "lookupBackValue", "pickFirst", "defaultValue",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 1, 53, 255, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2, 4, 7,
		4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2, 10, 7,
		10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15, 7, 15,
		2, 16, 7, 16, 2, 17, 7, 17, 2, 18, 7, 18, 2, 19, 7, 19, 2, 20, 7, 20, 2,
		21, 7, 21, 2, 22, 7, 22, 2, 23, 7, 23, 1, 0, 1, 0, 1, 0, 1, 1, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 5,
		1, 66, 8, 1, 10, 1, 12, 1, 69, 9, 1, 1, 1, 1, 1, 3, 1, 73, 8, 1, 1, 1,
		1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
		1, 1, 1, 1, 5, 1, 90, 8, 1, 10, 1, 12, 1, 93, 9, 1, 1, 2, 1, 2, 3, 2, 97,
		8, 2, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 3, 1, 4, 1, 4, 1, 4,
		1, 4, 1, 4, 1, 4, 1, 4, 3, 4, 114, 8, 4, 1, 5, 1, 5, 1, 5, 1, 5, 1, 5,
		1, 5, 1, 5, 1, 5, 1, 5, 1, 5, 1, 5, 3, 5, 127, 8, 5, 1, 5, 1, 5, 1, 5,
		1, 5, 1, 5, 1, 5, 5, 5, 135, 8, 5, 10, 5, 12, 5, 138, 9, 5, 1, 6, 1, 6,
		1, 6, 1, 6, 3, 6, 144, 8, 6, 1, 7, 1, 7, 1, 8, 1, 8, 1, 8, 1, 8, 1, 8,
		1, 8, 3, 8, 154, 8, 8, 1, 9, 1, 9, 1, 9, 1, 9, 1, 10, 1, 10, 1, 10, 1,
		10, 1, 10, 1, 10, 1, 10, 1, 10, 1, 10, 1, 10, 1, 10, 1, 10, 1, 10, 1, 10,
		1, 10, 1, 10, 3, 10, 176, 8, 10, 1, 10, 1, 10, 3, 10, 180, 8, 10, 1, 11,
		1, 11, 1, 11, 3, 11, 185, 8, 11, 1, 11, 1, 11, 1, 11, 3, 11, 190, 8, 11,
		1, 11, 1, 11, 1, 11, 3, 11, 195, 8, 11, 3, 11, 197, 8, 11, 1, 12, 1, 12,
		1, 13, 1, 13, 1, 14, 1, 14, 1, 14, 1, 14, 5, 14, 207, 8, 14, 10, 14, 12,
		14, 210, 9, 14, 1, 15, 1, 15, 1, 15, 1, 15, 1, 15, 1, 15, 3, 15, 218, 8,
		15, 1, 15, 1, 15, 1, 15, 3, 15, 223, 8, 15, 1, 16, 1, 16, 1, 17, 1, 17,
		1, 18, 1, 18, 1, 18, 1, 18, 5, 18, 233, 8, 18, 10, 18, 12, 18, 236, 9,
		18, 1, 18, 1, 18, 1, 19, 1, 19, 1, 20, 1, 20, 1, 20, 1, 20, 1, 21, 1, 21,
		1, 22, 1, 22, 1, 23, 1, 23, 1, 23, 1, 23, 1, 23, 1, 23, 0, 2, 2, 10, 24,
		0, 2, 4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 24, 26, 28, 30, 32, 34, 36,
		38, 40, 42, 44, 46, 0, 7, 1, 0, 33, 34, 1, 0, 20, 25, 1, 0, 50, 52, 1,
		0, 8, 11, 1, 0, 12, 15, 2, 0, 19, 19, 21, 21, 1, 0, 44, 46, 261, 0, 48,
		1, 0, 0, 0, 2, 72, 1, 0, 0, 0, 4, 94, 1, 0, 0, 0, 6, 98, 1, 0, 0, 0, 8,
		113, 1, 0, 0, 0, 10, 126, 1, 0, 0, 0, 12, 143, 1, 0, 0, 0, 14, 145, 1,
		0, 0, 0, 16, 153, 1, 0, 0, 0, 18, 155, 1, 0, 0, 0, 20, 179, 1, 0, 0, 0,
		22, 196, 1, 0, 0, 0, 24, 198, 1, 0, 0, 0, 26, 200, 1, 0, 0, 0, 28, 202,
		1, 0, 0, 0, 30, 222, 1, 0, 0, 0, 32, 224, 1, 0, 0, 0, 34, 226, 1, 0, 0,
		0, 36, 228, 1, 0, 0, 0, 38, 239, 1, 0, 0, 0, 40, 241, 1, 0, 0, 0, 42, 245,
		1, 0, 0, 0, 44, 247, 1, 0, 0, 0, 46, 249, 1, 0, 0, 0, 48, 49, 3, 2, 1,
		0, 49, 50, 5, 0, 0, 1, 50, 1, 1, 0, 0, 0, 51, 52, 6, 1, -1, 0, 52, 73,
		3, 12, 6, 0, 53, 54, 7, 0, 0, 0, 54, 73, 3, 12, 6, 0, 55, 56, 5, 31, 0,
		0, 56, 57, 3, 2, 1, 0, 57, 58, 5, 32, 0, 0, 58, 73, 1, 0, 0, 0, 59, 73,
		3, 4, 2, 0, 60, 61, 5, 53, 0, 0, 61, 62, 5, 31, 0, 0, 62, 67, 3, 2, 1,
		0, 63, 64, 5, 26, 0, 0, 64, 66, 3, 2, 1, 0, 65, 63, 1, 0, 0, 0, 66, 69,
		1, 0, 0, 0, 67, 65, 1, 0, 0, 0, 67, 68, 1, 0, 0, 0, 68, 70, 1, 0, 0, 0,
		69, 67, 1, 0, 0, 0, 70, 71, 5, 32, 0, 0, 71, 73, 1, 0, 0, 0, 72, 51, 1,
		0, 0, 0, 72, 53, 1, 0, 0, 0, 72, 55, 1, 0, 0, 0, 72, 59, 1, 0, 0, 0, 72,
		60, 1, 0, 0, 0, 73, 91, 1, 0, 0, 0, 74, 75, 10, 7, 0, 0, 75, 76, 5, 36,
		0, 0, 76, 90, 3, 2, 1, 8, 77, 78, 10, 6, 0, 0, 78, 79, 5, 35, 0, 0, 79,
		90, 3, 2, 1, 7, 80, 81, 10, 5, 0, 0, 81, 82, 5, 33, 0, 0, 82, 90, 3, 2,
		1, 6, 83, 84, 10, 4, 0, 0, 84, 85, 5, 34, 0, 0, 85, 90, 3, 2, 1, 5, 86,
		87, 10, 2, 0, 0, 87, 88, 5, 1, 0, 0, 88, 90, 3, 2, 1, 3, 89, 74, 1, 0,
		0, 0, 89, 77, 1, 0, 0, 0, 89, 80, 1, 0, 0, 0, 89, 83, 1, 0, 0, 0, 89, 86,
		1, 0, 0, 0, 90, 93, 1, 0, 0, 0, 91, 89, 1, 0, 0, 0, 91, 92, 1, 0, 0, 0,
		92, 3, 1, 0, 0, 0, 93, 91, 1, 0, 0, 0, 94, 96, 3, 6, 3, 0, 95, 97, 3, 8,
		4, 0, 96, 95, 1, 0, 0, 0, 96, 97, 1, 0, 0, 0, 97, 5, 1, 0, 0, 0, 98, 99,
		5, 2, 0, 0, 99, 100, 5, 31, 0, 0, 100, 101, 3, 10, 5, 0, 101, 102, 5, 32,
		0, 0, 102, 103, 5, 16, 0, 0, 103, 104, 3, 2, 1, 0, 104, 105, 5, 17, 0,
		0, 105, 7, 1, 0, 0, 0, 106, 107, 5, 3, 0, 0, 107, 114, 3, 4, 2, 0, 108,
		109, 5, 3, 0, 0, 109, 110, 5, 16, 0, 0, 110, 111, 3, 2, 1, 0, 111, 112,
		5, 17, 0, 0, 112, 114, 1, 0, 0, 0, 113, 106, 1, 0, 0, 0, 113, 108, 1, 0,
		0, 0, 114, 9, 1, 0, 0, 0, 115, 116, 6, 5, -1, 0, 116, 117, 5, 31, 0, 0,
		117, 118, 3, 10, 5, 0, 118, 119, 5, 32, 0, 0, 119, 127, 1, 0, 0, 0, 120,
		121, 5, 6, 0, 0, 121, 127, 3, 10, 5, 4, 122, 123, 3, 2, 1, 0, 123, 124,
		7, 1, 0, 0, 124, 125, 3, 2, 1, 0, 125, 127, 1, 0, 0, 0, 126, 115, 1, 0,
		0, 0, 126, 120, 1, 0, 0, 0, 126, 122, 1, 0, 0, 0, 127, 136, 1, 0, 0, 0,
		128, 129, 10, 3, 0, 0, 129, 130, 5, 4, 0, 0, 130, 135, 3, 10, 5, 4, 131,
		132, 10, 2, 0, 0, 132, 133, 5, 5, 0, 0, 133, 135, 3, 10, 5, 3, 134, 128,
		1, 0, 0, 0, 134, 131, 1, 0, 0, 0, 135, 138, 1, 0, 0, 0, 136, 134, 1, 0,
		0, 0, 136, 137, 1, 0, 0, 0, 137, 11, 1, 0, 0, 0, 138, 136, 1, 0, 0, 0,
		139, 144, 3, 16, 8, 0, 140, 144, 3, 20, 10, 0, 141, 144, 3, 18, 9, 0, 142,
		144, 3, 14, 7, 0, 143, 139, 1, 0, 0, 0, 143, 140, 1, 0, 0, 0, 143, 141,
		1, 0, 0, 0, 143, 142, 1, 0, 0, 0, 144, 13, 1, 0, 0, 0, 145, 146, 7, 2,
		0, 0, 146, 15, 1, 0, 0, 0, 147, 148, 7, 3, 0, 0, 148, 154, 5, 53, 0, 0,
		149, 150, 7, 3, 0, 0, 150, 151, 5, 53, 0, 0, 151, 152, 5, 18, 0, 0, 152,
		154, 5, 53, 0, 0, 153, 147, 1, 0, 0, 0, 153, 149, 1, 0, 0, 0, 154, 17,
		1, 0, 0, 0, 155, 156, 5, 7, 0, 0, 156, 157, 5, 53, 0, 0, 157, 158, 5, 7,
		0, 0, 158, 19, 1, 0, 0, 0, 159, 160, 7, 4, 0, 0, 160, 161, 3, 24, 12, 0,
		161, 162, 5, 18, 0, 0, 162, 163, 3, 26, 13, 0, 163, 164, 5, 16, 0, 0, 164,
		165, 3, 22, 11, 0, 165, 166, 5, 17, 0, 0, 166, 180, 1, 0, 0, 0, 167, 168,
		7, 4, 0, 0, 168, 169, 3, 24, 12, 0, 169, 170, 5, 18, 0, 0, 170, 171, 3,
		26, 13, 0, 171, 172, 5, 16, 0, 0, 172, 175, 3, 44, 22, 0, 173, 174, 5,
		28, 0, 0, 174, 176, 3, 46, 23, 0, 175, 173, 1, 0, 0, 0, 175, 176, 1, 0,
		0, 0, 176, 177, 1, 0, 0, 0, 177, 178, 5, 17, 0, 0, 178, 180, 1, 0, 0, 0,
		179, 159, 1, 0, 0, 0, 179, 167, 1, 0, 0, 0, 180, 21, 1, 0, 0, 0, 181, 184,
		3, 28, 14, 0, 182, 183, 5, 28, 0, 0, 183, 185, 3, 22, 11, 0, 184, 182,
		1, 0, 0, 0, 184, 185, 1, 0, 0, 0, 185, 197, 1, 0, 0, 0, 186, 189, 3, 40,
		20, 0, 187, 188, 5, 28, 0, 0, 188, 190, 3, 22, 11, 0, 189, 187, 1, 0, 0,
		0, 189, 190, 1, 0, 0, 0, 190, 197, 1, 0, 0, 0, 191, 194, 3, 46, 23, 0,
		192, 193, 5, 28, 0, 0, 193, 195, 3, 22, 11, 0, 194, 192, 1, 0, 0, 0, 194,
		195, 1, 0, 0, 0, 195, 197, 1, 0, 0, 0, 196, 181, 1, 0, 0, 0, 196, 186,
		1, 0, 0, 0, 196, 191, 1, 0, 0, 0, 197, 23, 1, 0, 0, 0, 198, 199, 5, 53,
		0, 0, 199, 25, 1, 0, 0, 0, 200, 201, 5, 53, 0, 0, 201, 27, 1, 0, 0, 0,
		202, 203, 5, 40, 0, 0, 203, 208, 3, 30, 15, 0, 204, 205, 5, 26, 0, 0, 205,
		207, 3, 30, 15, 0, 206, 204, 1, 0, 0, 0, 207, 210, 1, 0, 0, 0, 208, 206,
		1, 0, 0, 0, 208, 209, 1, 0, 0, 0, 209, 29, 1, 0, 0, 0, 210, 208, 1, 0,
		0, 0, 211, 212, 3, 32, 16, 0, 212, 213, 7, 5, 0, 0, 213, 214, 3, 34, 17,
		0, 214, 223, 1, 0, 0, 0, 215, 217, 3, 32, 16, 0, 216, 218, 5, 30, 0, 0,
		217, 216, 1, 0, 0, 0, 217, 218, 1, 0, 0, 0, 218, 219, 1, 0, 0, 0, 219,
		220, 5, 29, 0, 0, 220, 221, 3, 36, 18, 0, 221, 223, 1, 0, 0, 0, 222, 211,
		1, 0, 0, 0, 222, 215, 1, 0, 0, 0, 223, 31, 1, 0, 0, 0, 224, 225, 5, 53,
		0, 0, 225, 33, 1, 0, 0, 0, 226, 227, 5, 50, 0, 0, 227, 35, 1, 0, 0, 0,
		228, 229, 5, 31, 0, 0, 229, 234, 3, 38, 19, 0, 230, 231, 5, 26, 0, 0, 231,
		233, 3, 38, 19, 0, 232, 230, 1, 0, 0, 0, 233, 236, 1, 0, 0, 0, 234, 232,
		1, 0, 0, 0, 234, 235, 1, 0, 0, 0, 235, 237, 1, 0, 0, 0, 236, 234, 1, 0,
		0, 0, 237, 238, 5, 32, 0, 0, 238, 37, 1, 0, 0, 0, 239, 240, 5, 50, 0, 0,
		240, 39, 1, 0, 0, 0, 241, 242, 5, 42, 0, 0, 242, 243, 5, 19, 0, 0, 243,
		244, 3, 42, 21, 0, 244, 41, 1, 0, 0, 0, 245, 246, 5, 52, 0, 0, 246, 43,
		1, 0, 0, 0, 247, 248, 5, 41, 0, 0, 248, 45, 1, 0, 0, 0, 249, 250, 5, 43,
		0, 0, 250, 251, 5, 50, 0, 0, 251, 252, 5, 26, 0, 0, 252, 253, 7, 6, 0,
		0, 253, 47, 1, 0, 0, 0, 21, 67, 72, 89, 91, 96, 113, 126, 134, 136, 143,
		153, 175, 179, 184, 189, 194, 196, 208, 217, 222, 234,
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

// VariableParserInit initializes any static state used to implement VariableParser. By default the
// static state used to implement the parser is lazily initialized during the first call to
// NewVariableParser(). You can call this function if you wish to initialize the static state ahead
// of time.
func VariableParserInit() {
	staticData := &VariableParserParserStaticData
	staticData.once.Do(variableparserParserInit)
}

// NewVariableParser produces a new parser instance for the optional input antlr.TokenStream.
func NewVariableParser(input antlr.TokenStream) *VariableParser {
	VariableParserInit()
	this := new(VariableParser)
	this.BaseParser = antlr.NewBaseParser(input)
	staticData := &VariableParserParserStaticData
	this.Interpreter = antlr.NewParserATNSimulator(this, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	this.RuleNames = staticData.RuleNames
	this.LiteralNames = staticData.LiteralNames
	this.SymbolicNames = staticData.SymbolicNames
	this.GrammarFileName = "VariableParser.g4"

	return this
}

// VariableParser tokens.
const (
	VariableParserEOF           = antlr.TokenEOF
	VariableParserCONCAT        = 1
	VariableParserIF            = 2
	VariableParserELSE          = 3
	VariableParserAND           = 4
	VariableParserOR            = 5
	VariableParserNOT_L         = 6
	VariableParserQUESTION      = 7
	VariableParserAT_AT         = 8
	VariableParserAT_HASH       = 9
	VariableParserAT_QUARTER    = 10
	VariableParserAT_YEAR       = 11
	VariableParserHASH_QUARTER  = 12
	VariableParserHASH_YEAR     = 13
	VariableParserDOLLAR        = 14
	VariableParserHASH          = 15
	VariableParserLPAREN        = 16
	VariableParserRPAREN        = 17
	VariableParserDOT           = 18
	VariableParserEQUAL         = 19
	VariableParserEQUAL_TO      = 20
	VariableParserNOT_EQUAL     = 21
	VariableParserGT            = 22
	VariableParserGTE           = 23
	VariableParserLT            = 24
	VariableParserLTE           = 25
	VariableParserCOMMA         = 26
	VariableParserQUOTE         = 27
	VariableParserSEMICOLON     = 28
	VariableParserIN            = 29
	VariableParserNOT           = 30
	VariableParserLBRACKET      = 31
	VariableParserRBRACKET      = 32
	VariableParserPLUS          = 33
	VariableParserMINUS         = 34
	VariableParserMULTIPLY      = 35
	VariableParserDIVIDE        = 36
	VariableParserSUBTOTAL      = 37
	VariableParserROWS_AFTER    = 38
	VariableParserFILTER        = 39
	VariableParserLOOKUP_DATA   = 40
	VariableParserPICK_FIRST    = 41
	VariableParserLOOK_BACK     = 42
	VariableParserDEFAULT_VALUE = 43
	VariableParserINT           = 44
	VariableParserSTR           = 45
	VariableParserDEC           = 46
	VariableParserWS            = 47
	VariableParserLINE_COMMENT  = 48
	VariableParserCOMMENT       = 49
	VariableParserSTRING        = 50
	VariableParserDECIMAL_VALUE = 51
	VariableParserNUMBER        = 52
	VariableParserIDENTIFIER    = 53
)

// VariableParser rules.
const (
	VariableParserRULE_reportVariableExpression = 0
	VariableParserRULE_expression               = 1
	VariableParserRULE_conditionalExpression    = 2
	VariableParserRULE_ifExpression             = 3
	VariableParserRULE_elseExpression           = 4
	VariableParserRULE_logicalExpression        = 5
	VariableParserRULE_valueExpression          = 6
	VariableParserRULE_literalExpression        = 7
	VariableParserRULE_variableNameExpression   = 8
	VariableParserRULE_userInputExpression      = 9
	VariableParserRULE_templateExpression       = 10
	VariableParserRULE_templateCondition        = 11
	VariableParserRULE_dataObject               = 12
	VariableParserRULE_dataObjectColumn         = 13
	VariableParserRULE_lookupData               = 14
	VariableParserRULE_filterValues             = 15
	VariableParserRULE_filterCol                = 16
	VariableParserRULE_filterColValue           = 17
	VariableParserRULE_filterInColValue         = 18
	VariableParserRULE_filterColListValue       = 19
	VariableParserRULE_lookBack                 = 20
	VariableParserRULE_lookupBackValue          = 21
	VariableParserRULE_pickFirst                = 22
	VariableParserRULE_defaultValue             = 23
)

// IReportVariableExpressionContext is an interface to support dynamic dispatch.
type IReportVariableExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	Expression() IExpressionContext
	EOF() antlr.TerminalNode

	// IsReportVariableExpressionContext differentiates from other interfaces.
	IsReportVariableExpressionContext()
}

type ReportVariableExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyReportVariableExpressionContext() *ReportVariableExpressionContext {
	var p = new(ReportVariableExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_reportVariableExpression
	return p
}

func InitEmptyReportVariableExpressionContext(p *ReportVariableExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_reportVariableExpression
}

func (*ReportVariableExpressionContext) IsReportVariableExpressionContext() {}

func NewReportVariableExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ReportVariableExpressionContext {
	var p = new(ReportVariableExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_reportVariableExpression

	return p
}

func (s *ReportVariableExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ReportVariableExpressionContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ReportVariableExpressionContext) EOF() antlr.TerminalNode {
	return s.GetToken(VariableParserEOF, 0)
}

func (s *ReportVariableExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ReportVariableExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ReportVariableExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterReportVariableExpression(s)
	}
}

func (s *ReportVariableExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitReportVariableExpression(s)
	}
}

func (s *ReportVariableExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitReportVariableExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) ReportVariableExpression() (localctx IReportVariableExpressionContext) {
	localctx = NewReportVariableExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 0, VariableParserRULE_reportVariableExpression)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(48)
		p.expression(0)
	}
	{
		p.SetState(49)
		p.Match(VariableParserEOF)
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

// IExpressionContext is an interface to support dynamic dispatch.
type IExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsExpressionContext differentiates from other interfaces.
	IsExpressionContext()
}

type ExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyExpressionContext() *ExpressionContext {
	var p = new(ExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_expression
	return p
}

func InitEmptyExpressionContext(p *ExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_expression
}

func (*ExpressionContext) IsExpressionContext() {}

func NewExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ExpressionContext {
	var p = new(ExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_expression

	return p
}

func (s *ExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ExpressionContext) CopyAll(ctx *ExpressionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *ExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type ConcatValueExpressionContext struct {
	ExpressionContext
	left  IExpressionContext
	right IExpressionContext
}

func NewConcatValueExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ConcatValueExpressionContext {
	var p = new(ConcatValueExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ConcatValueExpressionContext) GetLeft() IExpressionContext { return s.left }

func (s *ConcatValueExpressionContext) GetRight() IExpressionContext { return s.right }

func (s *ConcatValueExpressionContext) SetLeft(v IExpressionContext) { s.left = v }

func (s *ConcatValueExpressionContext) SetRight(v IExpressionContext) { s.right = v }

func (s *ConcatValueExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ConcatValueExpressionContext) CONCAT() antlr.TerminalNode {
	return s.GetToken(VariableParserCONCAT, 0)
}

func (s *ConcatValueExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ConcatValueExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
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

	return t.(IExpressionContext)
}

func (s *ConcatValueExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterConcatValueExpression(s)
	}
}

func (s *ConcatValueExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitConcatValueExpression(s)
	}
}

func (s *ConcatValueExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitConcatValueExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type ConditionalValueExpressionContext struct {
	ExpressionContext
}

func NewConditionalValueExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ConditionalValueExpressionContext {
	var p = new(ConditionalValueExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ConditionalValueExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ConditionalValueExpressionContext) ConditionalExpression() IConditionalExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IConditionalExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IConditionalExpressionContext)
}

func (s *ConditionalValueExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterConditionalValueExpression(s)
	}
}

func (s *ConditionalValueExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitConditionalValueExpression(s)
	}
}

func (s *ConditionalValueExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitConditionalValueExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArithMultiplyExpressionContext struct {
	ExpressionContext
	left     IExpressionContext
	operator antlr.Token
	right    IExpressionContext
}

func NewArithMultiplyExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArithMultiplyExpressionContext {
	var p = new(ArithMultiplyExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ArithMultiplyExpressionContext) GetOperator() antlr.Token { return s.operator }

func (s *ArithMultiplyExpressionContext) SetOperator(v antlr.Token) { s.operator = v }

func (s *ArithMultiplyExpressionContext) GetLeft() IExpressionContext { return s.left }

func (s *ArithMultiplyExpressionContext) GetRight() IExpressionContext { return s.right }

func (s *ArithMultiplyExpressionContext) SetLeft(v IExpressionContext) { s.left = v }

func (s *ArithMultiplyExpressionContext) SetRight(v IExpressionContext) { s.right = v }

func (s *ArithMultiplyExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArithMultiplyExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ArithMultiplyExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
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

	return t.(IExpressionContext)
}

func (s *ArithMultiplyExpressionContext) MULTIPLY() antlr.TerminalNode {
	return s.GetToken(VariableParserMULTIPLY, 0)
}

func (s *ArithMultiplyExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterArithMultiplyExpression(s)
	}
}

func (s *ArithMultiplyExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitArithMultiplyExpression(s)
	}
}

func (s *ArithMultiplyExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitArithMultiplyExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArithSubExpressionContext struct {
	ExpressionContext
	left     IExpressionContext
	operator antlr.Token
	right    IExpressionContext
}

func NewArithSubExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArithSubExpressionContext {
	var p = new(ArithSubExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ArithSubExpressionContext) GetOperator() antlr.Token { return s.operator }

func (s *ArithSubExpressionContext) SetOperator(v antlr.Token) { s.operator = v }

func (s *ArithSubExpressionContext) GetLeft() IExpressionContext { return s.left }

func (s *ArithSubExpressionContext) GetRight() IExpressionContext { return s.right }

func (s *ArithSubExpressionContext) SetLeft(v IExpressionContext) { s.left = v }

func (s *ArithSubExpressionContext) SetRight(v IExpressionContext) { s.right = v }

func (s *ArithSubExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArithSubExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ArithSubExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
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

	return t.(IExpressionContext)
}

func (s *ArithSubExpressionContext) MINUS() antlr.TerminalNode {
	return s.GetToken(VariableParserMINUS, 0)
}

func (s *ArithSubExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterArithSubExpression(s)
	}
}

func (s *ArithSubExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitArithSubExpression(s)
	}
}

func (s *ArithSubExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitArithSubExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type FunctionCallExpressionContext struct {
	ExpressionContext
	functionName antlr.Token
	_expression  IExpressionContext
	argument     []IExpressionContext
}

func NewFunctionCallExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *FunctionCallExpressionContext {
	var p = new(FunctionCallExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *FunctionCallExpressionContext) GetFunctionName() antlr.Token { return s.functionName }

func (s *FunctionCallExpressionContext) SetFunctionName(v antlr.Token) { s.functionName = v }

func (s *FunctionCallExpressionContext) Get_expression() IExpressionContext { return s._expression }

func (s *FunctionCallExpressionContext) Set_expression(v IExpressionContext) { s._expression = v }

func (s *FunctionCallExpressionContext) GetArgument() []IExpressionContext { return s.argument }

func (s *FunctionCallExpressionContext) SetArgument(v []IExpressionContext) { s.argument = v }

func (s *FunctionCallExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FunctionCallExpressionContext) LBRACKET() antlr.TerminalNode {
	return s.GetToken(VariableParserLBRACKET, 0)
}

func (s *FunctionCallExpressionContext) RBRACKET() antlr.TerminalNode {
	return s.GetToken(VariableParserRBRACKET, 0)
}

func (s *FunctionCallExpressionContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(VariableParserIDENTIFIER, 0)
}

func (s *FunctionCallExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *FunctionCallExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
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

	return t.(IExpressionContext)
}

func (s *FunctionCallExpressionContext) AllCOMMA() []antlr.TerminalNode {
	return s.GetTokens(VariableParserCOMMA)
}

func (s *FunctionCallExpressionContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(VariableParserCOMMA, i)
}

func (s *FunctionCallExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterFunctionCallExpression(s)
	}
}

func (s *FunctionCallExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitFunctionCallExpression(s)
	}
}

func (s *FunctionCallExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitFunctionCallExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type SimpleExpressionContext struct {
	ExpressionContext
}

func NewSimpleExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SimpleExpressionContext {
	var p = new(SimpleExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *SimpleExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SimpleExpressionContext) ValueExpression() IValueExpressionContext {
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

func (s *SimpleExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterSimpleExpression(s)
	}
}

func (s *SimpleExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitSimpleExpression(s)
	}
}

func (s *SimpleExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitSimpleExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArithDivideExpressionContext struct {
	ExpressionContext
	left     IExpressionContext
	operator antlr.Token
	right    IExpressionContext
}

func NewArithDivideExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArithDivideExpressionContext {
	var p = new(ArithDivideExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ArithDivideExpressionContext) GetOperator() antlr.Token { return s.operator }

func (s *ArithDivideExpressionContext) SetOperator(v antlr.Token) { s.operator = v }

func (s *ArithDivideExpressionContext) GetLeft() IExpressionContext { return s.left }

func (s *ArithDivideExpressionContext) GetRight() IExpressionContext { return s.right }

func (s *ArithDivideExpressionContext) SetLeft(v IExpressionContext) { s.left = v }

func (s *ArithDivideExpressionContext) SetRight(v IExpressionContext) { s.right = v }

func (s *ArithDivideExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArithDivideExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ArithDivideExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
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

	return t.(IExpressionContext)
}

func (s *ArithDivideExpressionContext) DIVIDE() antlr.TerminalNode {
	return s.GetToken(VariableParserDIVIDE, 0)
}

func (s *ArithDivideExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterArithDivideExpression(s)
	}
}

func (s *ArithDivideExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitArithDivideExpression(s)
	}
}

func (s *ArithDivideExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitArithDivideExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type UnaryExpressionContext struct {
	ExpressionContext
}

func NewUnaryExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *UnaryExpressionContext {
	var p = new(UnaryExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *UnaryExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *UnaryExpressionContext) ValueExpression() IValueExpressionContext {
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

func (s *UnaryExpressionContext) MINUS() antlr.TerminalNode {
	return s.GetToken(VariableParserMINUS, 0)
}

func (s *UnaryExpressionContext) PLUS() antlr.TerminalNode {
	return s.GetToken(VariableParserPLUS, 0)
}

func (s *UnaryExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterUnaryExpression(s)
	}
}

func (s *UnaryExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitUnaryExpression(s)
	}
}

func (s *UnaryExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitUnaryExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type BracketExpressionContext struct {
	ExpressionContext
}

func NewBracketExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *BracketExpressionContext {
	var p = new(BracketExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *BracketExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *BracketExpressionContext) LBRACKET() antlr.TerminalNode {
	return s.GetToken(VariableParserLBRACKET, 0)
}

func (s *BracketExpressionContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *BracketExpressionContext) RBRACKET() antlr.TerminalNode {
	return s.GetToken(VariableParserRBRACKET, 0)
}

func (s *BracketExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterBracketExpression(s)
	}
}

func (s *BracketExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitBracketExpression(s)
	}
}

func (s *BracketExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitBracketExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type ArithAddExpressionContext struct {
	ExpressionContext
	left     IExpressionContext
	operator antlr.Token
	right    IExpressionContext
}

func NewArithAddExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *ArithAddExpressionContext {
	var p = new(ArithAddExpressionContext)

	InitEmptyExpressionContext(&p.ExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*ExpressionContext))

	return p
}

func (s *ArithAddExpressionContext) GetOperator() antlr.Token { return s.operator }

func (s *ArithAddExpressionContext) SetOperator(v antlr.Token) { s.operator = v }

func (s *ArithAddExpressionContext) GetLeft() IExpressionContext { return s.left }

func (s *ArithAddExpressionContext) GetRight() IExpressionContext { return s.right }

func (s *ArithAddExpressionContext) SetLeft(v IExpressionContext) { s.left = v }

func (s *ArithAddExpressionContext) SetRight(v IExpressionContext) { s.right = v }

func (s *ArithAddExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ArithAddExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *ArithAddExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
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

	return t.(IExpressionContext)
}

func (s *ArithAddExpressionContext) PLUS() antlr.TerminalNode {
	return s.GetToken(VariableParserPLUS, 0)
}

func (s *ArithAddExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterArithAddExpression(s)
	}
}

func (s *ArithAddExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitArithAddExpression(s)
	}
}

func (s *ArithAddExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitArithAddExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) Expression() (localctx IExpressionContext) {
	return p.expression(0)
}

func (p *VariableParser) expression(_p int) (localctx IExpressionContext) {
	var _parentctx antlr.ParserRuleContext = p.GetParserRuleContext()

	_parentState := p.GetState()
	localctx = NewExpressionContext(p, p.GetParserRuleContext(), _parentState)
	var _prevctx IExpressionContext = localctx
	var _ antlr.ParserRuleContext = _prevctx // TODO: To prevent unused variable warning.
	_startState := 2
	p.EnterRecursionRule(localctx, 2, VariableParserRULE_expression, _p)
	var _la int

	var _alt int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(72)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case VariableParserQUESTION, VariableParserAT_AT, VariableParserAT_HASH, VariableParserAT_QUARTER, VariableParserAT_YEAR, VariableParserHASH_QUARTER, VariableParserHASH_YEAR, VariableParserDOLLAR, VariableParserHASH, VariableParserSTRING, VariableParserDECIMAL_VALUE, VariableParserNUMBER:
		localctx = NewSimpleExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx

		{
			p.SetState(52)
			p.ValueExpression()
		}

	case VariableParserPLUS, VariableParserMINUS:
		localctx = NewUnaryExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(53)
			_la = p.GetTokenStream().LA(1)

			if !(_la == VariableParserPLUS || _la == VariableParserMINUS) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(54)
			p.ValueExpression()
		}

	case VariableParserLBRACKET:
		localctx = NewBracketExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(55)
			p.Match(VariableParserLBRACKET)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(56)
			p.expression(0)
		}
		{
			p.SetState(57)
			p.Match(VariableParserRBRACKET)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case VariableParserIF:
		localctx = NewConditionalValueExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(59)
			p.ConditionalExpression()
		}

	case VariableParserIDENTIFIER:
		localctx = NewFunctionCallExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(60)

			var _m = p.Match(VariableParserIDENTIFIER)

			localctx.(*FunctionCallExpressionContext).functionName = _m
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(61)
			p.Match(VariableParserLBRACKET)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(62)

			var _x = p.expression(0)

			localctx.(*FunctionCallExpressionContext)._expression = _x
		}
		localctx.(*FunctionCallExpressionContext).argument = append(localctx.(*FunctionCallExpressionContext).argument, localctx.(*FunctionCallExpressionContext)._expression)
		p.SetState(67)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		for _la == VariableParserCOMMA {
			{
				p.SetState(63)
				p.Match(VariableParserCOMMA)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(64)

				var _x = p.expression(0)

				localctx.(*FunctionCallExpressionContext)._expression = _x
			}
			localctx.(*FunctionCallExpressionContext).argument = append(localctx.(*FunctionCallExpressionContext).argument, localctx.(*FunctionCallExpressionContext)._expression)

			p.SetState(69)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}
			_la = p.GetTokenStream().LA(1)
		}
		{
			p.SetState(70)
			p.Match(VariableParserRBRACKET)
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
	p.SetState(91)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 3, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			if p.GetParseListeners() != nil {
				p.TriggerExitRuleEvent()
			}
			_prevctx = localctx
			p.SetState(89)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}

			switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 2, p.GetParserRuleContext()) {
			case 1:
				localctx = NewArithDivideExpressionContext(p, NewExpressionContext(p, _parentctx, _parentState))
				localctx.(*ArithDivideExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, VariableParserRULE_expression)
				p.SetState(74)

				if !(p.Precpred(p.GetParserRuleContext(), 7)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 7)", ""))
					goto errorExit
				}
				{
					p.SetState(75)

					var _m = p.Match(VariableParserDIVIDE)

					localctx.(*ArithDivideExpressionContext).operator = _m
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(76)

					var _x = p.expression(8)

					localctx.(*ArithDivideExpressionContext).right = _x
				}

			case 2:
				localctx = NewArithMultiplyExpressionContext(p, NewExpressionContext(p, _parentctx, _parentState))
				localctx.(*ArithMultiplyExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, VariableParserRULE_expression)
				p.SetState(77)

				if !(p.Precpred(p.GetParserRuleContext(), 6)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 6)", ""))
					goto errorExit
				}
				{
					p.SetState(78)

					var _m = p.Match(VariableParserMULTIPLY)

					localctx.(*ArithMultiplyExpressionContext).operator = _m
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(79)

					var _x = p.expression(7)

					localctx.(*ArithMultiplyExpressionContext).right = _x
				}

			case 3:
				localctx = NewArithAddExpressionContext(p, NewExpressionContext(p, _parentctx, _parentState))
				localctx.(*ArithAddExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, VariableParserRULE_expression)
				p.SetState(80)

				if !(p.Precpred(p.GetParserRuleContext(), 5)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 5)", ""))
					goto errorExit
				}
				{
					p.SetState(81)

					var _m = p.Match(VariableParserPLUS)

					localctx.(*ArithAddExpressionContext).operator = _m
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(82)

					var _x = p.expression(6)

					localctx.(*ArithAddExpressionContext).right = _x
				}

			case 4:
				localctx = NewArithSubExpressionContext(p, NewExpressionContext(p, _parentctx, _parentState))
				localctx.(*ArithSubExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, VariableParserRULE_expression)
				p.SetState(83)

				if !(p.Precpred(p.GetParserRuleContext(), 4)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 4)", ""))
					goto errorExit
				}
				{
					p.SetState(84)

					var _m = p.Match(VariableParserMINUS)

					localctx.(*ArithSubExpressionContext).operator = _m
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(85)

					var _x = p.expression(5)

					localctx.(*ArithSubExpressionContext).right = _x
				}

			case 5:
				localctx = NewConcatValueExpressionContext(p, NewExpressionContext(p, _parentctx, _parentState))
				localctx.(*ConcatValueExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, VariableParserRULE_expression)
				p.SetState(86)

				if !(p.Precpred(p.GetParserRuleContext(), 2)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 2)", ""))
					goto errorExit
				}
				{
					p.SetState(87)
					p.Match(VariableParserCONCAT)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(88)

					var _x = p.expression(3)

					localctx.(*ConcatValueExpressionContext).right = _x
				}

			case antlr.ATNInvalidAltNumber:
				goto errorExit
			}

		}
		p.SetState(93)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 3, p.GetParserRuleContext())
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

// IConditionalExpressionContext is an interface to support dynamic dispatch.
type IConditionalExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	IfExpression() IIfExpressionContext
	ElseExpression() IElseExpressionContext

	// IsConditionalExpressionContext differentiates from other interfaces.
	IsConditionalExpressionContext()
}

type ConditionalExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyConditionalExpressionContext() *ConditionalExpressionContext {
	var p = new(ConditionalExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_conditionalExpression
	return p
}

func InitEmptyConditionalExpressionContext(p *ConditionalExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_conditionalExpression
}

func (*ConditionalExpressionContext) IsConditionalExpressionContext() {}

func NewConditionalExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ConditionalExpressionContext {
	var p = new(ConditionalExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_conditionalExpression

	return p
}

func (s *ConditionalExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ConditionalExpressionContext) IfExpression() IIfExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IIfExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IIfExpressionContext)
}

func (s *ConditionalExpressionContext) ElseExpression() IElseExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IElseExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IElseExpressionContext)
}

func (s *ConditionalExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ConditionalExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ConditionalExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterConditionalExpression(s)
	}
}

func (s *ConditionalExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitConditionalExpression(s)
	}
}

func (s *ConditionalExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitConditionalExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) ConditionalExpression() (localctx IConditionalExpressionContext) {
	localctx = NewConditionalExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 4, VariableParserRULE_conditionalExpression)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(94)
		p.IfExpression()
	}
	p.SetState(96)
	p.GetErrorHandler().Sync(p)

	if p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 4, p.GetParserRuleContext()) == 1 {
		{
			p.SetState(95)
			p.ElseExpression()
		}

	} else if p.HasError() { // JIM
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

// IIfExpressionContext is an interface to support dynamic dispatch.
type IIfExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetLogicalCond returns the logicalCond rule contexts.
	GetLogicalCond() ILogicalExpressionContext

	// GetOutput returns the output rule contexts.
	GetOutput() IExpressionContext

	// SetLogicalCond sets the logicalCond rule contexts.
	SetLogicalCond(ILogicalExpressionContext)

	// SetOutput sets the output rule contexts.
	SetOutput(IExpressionContext)

	// Getter signatures
	IF() antlr.TerminalNode
	LBRACKET() antlr.TerminalNode
	RBRACKET() antlr.TerminalNode
	LPAREN() antlr.TerminalNode
	RPAREN() antlr.TerminalNode
	LogicalExpression() ILogicalExpressionContext
	Expression() IExpressionContext

	// IsIfExpressionContext differentiates from other interfaces.
	IsIfExpressionContext()
}

type IfExpressionContext struct {
	antlr.BaseParserRuleContext
	parser      antlr.Parser
	logicalCond ILogicalExpressionContext
	output      IExpressionContext
}

func NewEmptyIfExpressionContext() *IfExpressionContext {
	var p = new(IfExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_ifExpression
	return p
}

func InitEmptyIfExpressionContext(p *IfExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_ifExpression
}

func (*IfExpressionContext) IsIfExpressionContext() {}

func NewIfExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *IfExpressionContext {
	var p = new(IfExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_ifExpression

	return p
}

func (s *IfExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *IfExpressionContext) GetLogicalCond() ILogicalExpressionContext { return s.logicalCond }

func (s *IfExpressionContext) GetOutput() IExpressionContext { return s.output }

func (s *IfExpressionContext) SetLogicalCond(v ILogicalExpressionContext) { s.logicalCond = v }

func (s *IfExpressionContext) SetOutput(v IExpressionContext) { s.output = v }

func (s *IfExpressionContext) IF() antlr.TerminalNode {
	return s.GetToken(VariableParserIF, 0)
}

func (s *IfExpressionContext) LBRACKET() antlr.TerminalNode {
	return s.GetToken(VariableParserLBRACKET, 0)
}

func (s *IfExpressionContext) RBRACKET() antlr.TerminalNode {
	return s.GetToken(VariableParserRBRACKET, 0)
}

func (s *IfExpressionContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(VariableParserLPAREN, 0)
}

func (s *IfExpressionContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(VariableParserRPAREN, 0)
}

func (s *IfExpressionContext) LogicalExpression() ILogicalExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILogicalExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILogicalExpressionContext)
}

func (s *IfExpressionContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *IfExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *IfExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *IfExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterIfExpression(s)
	}
}

func (s *IfExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitIfExpression(s)
	}
}

func (s *IfExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitIfExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) IfExpression() (localctx IIfExpressionContext) {
	localctx = NewIfExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 6, VariableParserRULE_ifExpression)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(98)
		p.Match(VariableParserIF)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(99)
		p.Match(VariableParserLBRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(100)

		var _x = p.logicalExpression(0)

		localctx.(*IfExpressionContext).logicalCond = _x
	}
	{
		p.SetState(101)
		p.Match(VariableParserRBRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(102)
		p.Match(VariableParserLPAREN)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(103)

		var _x = p.expression(0)

		localctx.(*IfExpressionContext).output = _x
	}
	{
		p.SetState(104)
		p.Match(VariableParserRPAREN)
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

// IElseExpressionContext is an interface to support dynamic dispatch.
type IElseExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetOutput returns the output rule contexts.
	GetOutput() IExpressionContext

	// SetOutput sets the output rule contexts.
	SetOutput(IExpressionContext)

	// Getter signatures
	ELSE() antlr.TerminalNode
	ConditionalExpression() IConditionalExpressionContext
	LPAREN() antlr.TerminalNode
	RPAREN() antlr.TerminalNode
	Expression() IExpressionContext

	// IsElseExpressionContext differentiates from other interfaces.
	IsElseExpressionContext()
}

type ElseExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	output IExpressionContext
}

func NewEmptyElseExpressionContext() *ElseExpressionContext {
	var p = new(ElseExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_elseExpression
	return p
}

func InitEmptyElseExpressionContext(p *ElseExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_elseExpression
}

func (*ElseExpressionContext) IsElseExpressionContext() {}

func NewElseExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ElseExpressionContext {
	var p = new(ElseExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_elseExpression

	return p
}

func (s *ElseExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *ElseExpressionContext) GetOutput() IExpressionContext { return s.output }

func (s *ElseExpressionContext) SetOutput(v IExpressionContext) { s.output = v }

func (s *ElseExpressionContext) ELSE() antlr.TerminalNode {
	return s.GetToken(VariableParserELSE, 0)
}

func (s *ElseExpressionContext) ConditionalExpression() IConditionalExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IConditionalExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IConditionalExpressionContext)
}

func (s *ElseExpressionContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(VariableParserLPAREN, 0)
}

func (s *ElseExpressionContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(VariableParserRPAREN, 0)
}

func (s *ElseExpressionContext) Expression() IExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *ElseExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *ElseExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *ElseExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterElseExpression(s)
	}
}

func (s *ElseExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitElseExpression(s)
	}
}

func (s *ElseExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitElseExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) ElseExpression() (localctx IElseExpressionContext) {
	localctx = NewElseExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 8, VariableParserRULE_elseExpression)
	p.SetState(113)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 5, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(106)
			p.Match(VariableParserELSE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(107)
			p.ConditionalExpression()
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(108)
			p.Match(VariableParserELSE)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(109)
			p.Match(VariableParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(110)

			var _x = p.expression(0)

			localctx.(*ElseExpressionContext).output = _x
		}
		{
			p.SetState(111)
			p.Match(VariableParserRPAREN)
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

// ILogicalExpressionContext is an interface to support dynamic dispatch.
type ILogicalExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsLogicalExpressionContext differentiates from other interfaces.
	IsLogicalExpressionContext()
}

type LogicalExpressionContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func NewEmptyLogicalExpressionContext() *LogicalExpressionContext {
	var p = new(LogicalExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_logicalExpression
	return p
}

func InitEmptyLogicalExpressionContext(p *LogicalExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_logicalExpression
}

func (*LogicalExpressionContext) IsLogicalExpressionContext() {}

func NewLogicalExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LogicalExpressionContext {
	var p = new(LogicalExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_logicalExpression

	return p
}

func (s *LogicalExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *LogicalExpressionContext) CopyAll(ctx *LogicalExpressionContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *LogicalExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

type LogicalNotExpressionContext struct {
	LogicalExpressionContext
}

func NewLogicalNotExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LogicalNotExpressionContext {
	var p = new(LogicalNotExpressionContext)

	InitEmptyLogicalExpressionContext(&p.LogicalExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*LogicalExpressionContext))

	return p
}

func (s *LogicalNotExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalNotExpressionContext) NOT_L() antlr.TerminalNode {
	return s.GetToken(VariableParserNOT_L, 0)
}

func (s *LogicalNotExpressionContext) LogicalExpression() ILogicalExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILogicalExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILogicalExpressionContext)
}

func (s *LogicalNotExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLogicalNotExpression(s)
	}
}

func (s *LogicalNotExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLogicalNotExpression(s)
	}
}

func (s *LogicalNotExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitLogicalNotExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type LogicalBracketExpressionContext struct {
	LogicalExpressionContext
}

func NewLogicalBracketExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LogicalBracketExpressionContext {
	var p = new(LogicalBracketExpressionContext)

	InitEmptyLogicalExpressionContext(&p.LogicalExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*LogicalExpressionContext))

	return p
}

func (s *LogicalBracketExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalBracketExpressionContext) LBRACKET() antlr.TerminalNode {
	return s.GetToken(VariableParserLBRACKET, 0)
}

func (s *LogicalBracketExpressionContext) LogicalExpression() ILogicalExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILogicalExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ILogicalExpressionContext)
}

func (s *LogicalBracketExpressionContext) RBRACKET() antlr.TerminalNode {
	return s.GetToken(VariableParserRBRACKET, 0)
}

func (s *LogicalBracketExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLogicalBracketExpression(s)
	}
}

func (s *LogicalBracketExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLogicalBracketExpression(s)
	}
}

func (s *LogicalBracketExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitLogicalBracketExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type LogicalCompExpressionContext struct {
	LogicalExpressionContext
	left      IExpressionContext
	logicalOp antlr.Token
	right     IExpressionContext
}

func NewLogicalCompExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LogicalCompExpressionContext {
	var p = new(LogicalCompExpressionContext)

	InitEmptyLogicalExpressionContext(&p.LogicalExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*LogicalExpressionContext))

	return p
}

func (s *LogicalCompExpressionContext) GetLogicalOp() antlr.Token { return s.logicalOp }

func (s *LogicalCompExpressionContext) SetLogicalOp(v antlr.Token) { s.logicalOp = v }

func (s *LogicalCompExpressionContext) GetLeft() IExpressionContext { return s.left }

func (s *LogicalCompExpressionContext) GetRight() IExpressionContext { return s.right }

func (s *LogicalCompExpressionContext) SetLeft(v IExpressionContext) { s.left = v }

func (s *LogicalCompExpressionContext) SetRight(v IExpressionContext) { s.right = v }

func (s *LogicalCompExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalCompExpressionContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *LogicalCompExpressionContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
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

	return t.(IExpressionContext)
}

func (s *LogicalCompExpressionContext) EQUAL_TO() antlr.TerminalNode {
	return s.GetToken(VariableParserEQUAL_TO, 0)
}

func (s *LogicalCompExpressionContext) NOT_EQUAL() antlr.TerminalNode {
	return s.GetToken(VariableParserNOT_EQUAL, 0)
}

func (s *LogicalCompExpressionContext) GT() antlr.TerminalNode {
	return s.GetToken(VariableParserGT, 0)
}

func (s *LogicalCompExpressionContext) GTE() antlr.TerminalNode {
	return s.GetToken(VariableParserGTE, 0)
}

func (s *LogicalCompExpressionContext) LT() antlr.TerminalNode {
	return s.GetToken(VariableParserLT, 0)
}

func (s *LogicalCompExpressionContext) LTE() antlr.TerminalNode {
	return s.GetToken(VariableParserLTE, 0)
}

func (s *LogicalCompExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLogicalCompExpression(s)
	}
}

func (s *LogicalCompExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLogicalCompExpression(s)
	}
}

func (s *LogicalCompExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitLogicalCompExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type LogicalAndExpressionContext struct {
	LogicalExpressionContext
	left  ILogicalExpressionContext
	right ILogicalExpressionContext
}

func NewLogicalAndExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LogicalAndExpressionContext {
	var p = new(LogicalAndExpressionContext)

	InitEmptyLogicalExpressionContext(&p.LogicalExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*LogicalExpressionContext))

	return p
}

func (s *LogicalAndExpressionContext) GetLeft() ILogicalExpressionContext { return s.left }

func (s *LogicalAndExpressionContext) GetRight() ILogicalExpressionContext { return s.right }

func (s *LogicalAndExpressionContext) SetLeft(v ILogicalExpressionContext) { s.left = v }

func (s *LogicalAndExpressionContext) SetRight(v ILogicalExpressionContext) { s.right = v }

func (s *LogicalAndExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalAndExpressionContext) AND() antlr.TerminalNode {
	return s.GetToken(VariableParserAND, 0)
}

func (s *LogicalAndExpressionContext) AllLogicalExpression() []ILogicalExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(ILogicalExpressionContext); ok {
			len++
		}
	}

	tst := make([]ILogicalExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(ILogicalExpressionContext); ok {
			tst[i] = t.(ILogicalExpressionContext)
			i++
		}
	}

	return tst
}

func (s *LogicalAndExpressionContext) LogicalExpression(i int) ILogicalExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILogicalExpressionContext); ok {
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

	return t.(ILogicalExpressionContext)
}

func (s *LogicalAndExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLogicalAndExpression(s)
	}
}

func (s *LogicalAndExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLogicalAndExpression(s)
	}
}

func (s *LogicalAndExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitLogicalAndExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

type LogicalOrExpressionContext struct {
	LogicalExpressionContext
	left  ILogicalExpressionContext
	right ILogicalExpressionContext
}

func NewLogicalOrExpressionContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *LogicalOrExpressionContext {
	var p = new(LogicalOrExpressionContext)

	InitEmptyLogicalExpressionContext(&p.LogicalExpressionContext)
	p.parser = parser
	p.CopyAll(ctx.(*LogicalExpressionContext))

	return p
}

func (s *LogicalOrExpressionContext) GetLeft() ILogicalExpressionContext { return s.left }

func (s *LogicalOrExpressionContext) GetRight() ILogicalExpressionContext { return s.right }

func (s *LogicalOrExpressionContext) SetLeft(v ILogicalExpressionContext) { s.left = v }

func (s *LogicalOrExpressionContext) SetRight(v ILogicalExpressionContext) { s.right = v }

func (s *LogicalOrExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LogicalOrExpressionContext) OR() antlr.TerminalNode {
	return s.GetToken(VariableParserOR, 0)
}

func (s *LogicalOrExpressionContext) AllLogicalExpression() []ILogicalExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(ILogicalExpressionContext); ok {
			len++
		}
	}

	tst := make([]ILogicalExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(ILogicalExpressionContext); ok {
			tst[i] = t.(ILogicalExpressionContext)
			i++
		}
	}

	return tst
}

func (s *LogicalOrExpressionContext) LogicalExpression(i int) ILogicalExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ILogicalExpressionContext); ok {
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

	return t.(ILogicalExpressionContext)
}

func (s *LogicalOrExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLogicalOrExpression(s)
	}
}

func (s *LogicalOrExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLogicalOrExpression(s)
	}
}

func (s *LogicalOrExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitLogicalOrExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) LogicalExpression() (localctx ILogicalExpressionContext) {
	return p.logicalExpression(0)
}

func (p *VariableParser) logicalExpression(_p int) (localctx ILogicalExpressionContext) {
	var _parentctx antlr.ParserRuleContext = p.GetParserRuleContext()

	_parentState := p.GetState()
	localctx = NewLogicalExpressionContext(p, p.GetParserRuleContext(), _parentState)
	var _prevctx ILogicalExpressionContext = localctx
	var _ antlr.ParserRuleContext = _prevctx // TODO: To prevent unused variable warning.
	_startState := 10
	p.EnterRecursionRule(localctx, 10, VariableParserRULE_logicalExpression, _p)
	var _la int

	var _alt int

	p.EnterOuterAlt(localctx, 1)
	p.SetState(126)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 6, p.GetParserRuleContext()) {
	case 1:
		localctx = NewLogicalBracketExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx

		{
			p.SetState(116)
			p.Match(VariableParserLBRACKET)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(117)
			p.logicalExpression(0)
		}
		{
			p.SetState(118)
			p.Match(VariableParserRBRACKET)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 2:
		localctx = NewLogicalNotExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(120)
			p.Match(VariableParserNOT_L)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(121)
			p.logicalExpression(4)
		}

	case 3:
		localctx = NewLogicalCompExpressionContext(p, localctx)
		p.SetParserRuleContext(localctx)
		_prevctx = localctx
		{
			p.SetState(122)

			var _x = p.expression(0)

			localctx.(*LogicalCompExpressionContext).left = _x
		}
		{
			p.SetState(123)

			var _lt = p.GetTokenStream().LT(1)

			localctx.(*LogicalCompExpressionContext).logicalOp = _lt

			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&66060288) != 0) {
				var _ri = p.GetErrorHandler().RecoverInline(p)

				localctx.(*LogicalCompExpressionContext).logicalOp = _ri
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(124)

			var _x = p.expression(0)

			localctx.(*LogicalCompExpressionContext).right = _x
		}

	case antlr.ATNInvalidAltNumber:
		goto errorExit
	}
	p.GetParserRuleContext().SetStop(p.GetTokenStream().LT(-1))
	p.SetState(136)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 8, p.GetParserRuleContext())
	if p.HasError() {
		goto errorExit
	}
	for _alt != 2 && _alt != antlr.ATNInvalidAltNumber {
		if _alt == 1 {
			if p.GetParseListeners() != nil {
				p.TriggerExitRuleEvent()
			}
			_prevctx = localctx
			p.SetState(134)
			p.GetErrorHandler().Sync(p)
			if p.HasError() {
				goto errorExit
			}

			switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 7, p.GetParserRuleContext()) {
			case 1:
				localctx = NewLogicalAndExpressionContext(p, NewLogicalExpressionContext(p, _parentctx, _parentState))
				localctx.(*LogicalAndExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, VariableParserRULE_logicalExpression)
				p.SetState(128)

				if !(p.Precpred(p.GetParserRuleContext(), 3)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 3)", ""))
					goto errorExit
				}
				{
					p.SetState(129)
					p.Match(VariableParserAND)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(130)

					var _x = p.logicalExpression(4)

					localctx.(*LogicalAndExpressionContext).right = _x
				}

			case 2:
				localctx = NewLogicalOrExpressionContext(p, NewLogicalExpressionContext(p, _parentctx, _parentState))
				localctx.(*LogicalOrExpressionContext).left = _prevctx

				p.PushNewRecursionContext(localctx, _startState, VariableParserRULE_logicalExpression)
				p.SetState(131)

				if !(p.Precpred(p.GetParserRuleContext(), 2)) {
					p.SetError(antlr.NewFailedPredicateException(p, "p.Precpred(p.GetParserRuleContext(), 2)", ""))
					goto errorExit
				}
				{
					p.SetState(132)
					p.Match(VariableParserOR)
					if p.HasError() {
						// Recognition error - abort rule
						goto errorExit
					}
				}
				{
					p.SetState(133)

					var _x = p.logicalExpression(3)

					localctx.(*LogicalOrExpressionContext).right = _x
				}

			case antlr.ATNInvalidAltNumber:
				goto errorExit
			}

		}
		p.SetState(138)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_alt = p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 8, p.GetParserRuleContext())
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

// IValueExpressionContext is an interface to support dynamic dispatch.
type IValueExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	VariableNameExpression() IVariableNameExpressionContext
	TemplateExpression() ITemplateExpressionContext
	UserInputExpression() IUserInputExpressionContext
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
	p.RuleIndex = VariableParserRULE_valueExpression
	return p
}

func InitEmptyValueExpressionContext(p *ValueExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_valueExpression
}

func (*ValueExpressionContext) IsValueExpressionContext() {}

func NewValueExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *ValueExpressionContext {
	var p = new(ValueExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_valueExpression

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

func (s *ValueExpressionContext) TemplateExpression() ITemplateExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITemplateExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITemplateExpressionContext)
}

func (s *ValueExpressionContext) UserInputExpression() IUserInputExpressionContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IUserInputExpressionContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IUserInputExpressionContext)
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
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterValueExpression(s)
	}
}

func (s *ValueExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitValueExpression(s)
	}
}

func (s *ValueExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitValueExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) ValueExpression() (localctx IValueExpressionContext) {
	localctx = NewValueExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 12, VariableParserRULE_valueExpression)
	p.SetState(143)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case VariableParserAT_AT, VariableParserAT_HASH, VariableParserAT_QUARTER, VariableParserAT_YEAR:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(139)
			p.VariableNameExpression()
		}

	case VariableParserHASH_QUARTER, VariableParserHASH_YEAR, VariableParserDOLLAR, VariableParserHASH:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(140)
			p.TemplateExpression()
		}

	case VariableParserQUESTION:
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(141)
			p.UserInputExpression()
		}

	case VariableParserSTRING, VariableParserDECIMAL_VALUE, VariableParserNUMBER:
		p.EnterOuterAlt(localctx, 4)
		{
			p.SetState(142)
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
	DECIMAL_VALUE() antlr.TerminalNode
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
	p.RuleIndex = VariableParserRULE_literalExpression
	return p
}

func InitEmptyLiteralExpressionContext(p *LiteralExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_literalExpression
}

func (*LiteralExpressionContext) IsLiteralExpressionContext() {}

func NewLiteralExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LiteralExpressionContext {
	var p = new(LiteralExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_literalExpression

	return p
}

func (s *LiteralExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *LiteralExpressionContext) DECIMAL_VALUE() antlr.TerminalNode {
	return s.GetToken(VariableParserDECIMAL_VALUE, 0)
}

func (s *LiteralExpressionContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(VariableParserNUMBER, 0)
}

func (s *LiteralExpressionContext) STRING() antlr.TerminalNode {
	return s.GetToken(VariableParserSTRING, 0)
}

func (s *LiteralExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LiteralExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LiteralExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLiteralExpression(s)
	}
}

func (s *LiteralExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLiteralExpression(s)
	}
}

func (s *LiteralExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitLiteralExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) LiteralExpression() (localctx ILiteralExpressionContext) {
	localctx = NewLiteralExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 14, VariableParserRULE_literalExpression)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(145)
		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&7881299347898368) != 0) {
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
	AT_HASH() antlr.TerminalNode
	AT_QUARTER() antlr.TerminalNode
	AT_YEAR() antlr.TerminalNode
	AllIDENTIFIER() []antlr.TerminalNode
	IDENTIFIER(i int) antlr.TerminalNode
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
	p.RuleIndex = VariableParserRULE_variableNameExpression
	return p
}

func InitEmptyVariableNameExpressionContext(p *VariableNameExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_variableNameExpression
}

func (*VariableNameExpressionContext) IsVariableNameExpressionContext() {}

func NewVariableNameExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *VariableNameExpressionContext {
	var p = new(VariableNameExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_variableNameExpression

	return p
}

func (s *VariableNameExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *VariableNameExpressionContext) GetVarName() antlr.Token { return s.varName }

func (s *VariableNameExpressionContext) GetReportName() antlr.Token { return s.reportName }

func (s *VariableNameExpressionContext) SetVarName(v antlr.Token) { s.varName = v }

func (s *VariableNameExpressionContext) SetReportName(v antlr.Token) { s.reportName = v }

func (s *VariableNameExpressionContext) AT_AT() antlr.TerminalNode {
	return s.GetToken(VariableParserAT_AT, 0)
}

func (s *VariableNameExpressionContext) AT_HASH() antlr.TerminalNode {
	return s.GetToken(VariableParserAT_HASH, 0)
}

func (s *VariableNameExpressionContext) AT_QUARTER() antlr.TerminalNode {
	return s.GetToken(VariableParserAT_QUARTER, 0)
}

func (s *VariableNameExpressionContext) AT_YEAR() antlr.TerminalNode {
	return s.GetToken(VariableParserAT_YEAR, 0)
}

func (s *VariableNameExpressionContext) AllIDENTIFIER() []antlr.TerminalNode {
	return s.GetTokens(VariableParserIDENTIFIER)
}

func (s *VariableNameExpressionContext) IDENTIFIER(i int) antlr.TerminalNode {
	return s.GetToken(VariableParserIDENTIFIER, i)
}

func (s *VariableNameExpressionContext) DOT() antlr.TerminalNode {
	return s.GetToken(VariableParserDOT, 0)
}

func (s *VariableNameExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *VariableNameExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *VariableNameExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterVariableNameExpression(s)
	}
}

func (s *VariableNameExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitVariableNameExpression(s)
	}
}

func (s *VariableNameExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitVariableNameExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) VariableNameExpression() (localctx IVariableNameExpressionContext) {
	localctx = NewVariableNameExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 16, VariableParserRULE_variableNameExpression)
	var _la int

	p.SetState(153)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 10, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(147)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&3840) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(148)

			var _m = p.Match(VariableParserIDENTIFIER)

			localctx.(*VariableNameExpressionContext).varName = _m
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(149)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&3840) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(150)

			var _m = p.Match(VariableParserIDENTIFIER)

			localctx.(*VariableNameExpressionContext).reportName = _m
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(151)
			p.Match(VariableParserDOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(152)

			var _m = p.Match(VariableParserIDENTIFIER)

			localctx.(*VariableNameExpressionContext).varName = _m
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

// IUserInputExpressionContext is an interface to support dynamic dispatch.
type IUserInputExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetUserInputName returns the userInputName token.
	GetUserInputName() antlr.Token

	// SetUserInputName sets the userInputName token.
	SetUserInputName(antlr.Token)

	// Getter signatures
	AllQUESTION() []antlr.TerminalNode
	QUESTION(i int) antlr.TerminalNode
	IDENTIFIER() antlr.TerminalNode

	// IsUserInputExpressionContext differentiates from other interfaces.
	IsUserInputExpressionContext()
}

type UserInputExpressionContext struct {
	antlr.BaseParserRuleContext
	parser        antlr.Parser
	userInputName antlr.Token
}

func NewEmptyUserInputExpressionContext() *UserInputExpressionContext {
	var p = new(UserInputExpressionContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_userInputExpression
	return p
}

func InitEmptyUserInputExpressionContext(p *UserInputExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_userInputExpression
}

func (*UserInputExpressionContext) IsUserInputExpressionContext() {}

func NewUserInputExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *UserInputExpressionContext {
	var p = new(UserInputExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_userInputExpression

	return p
}

func (s *UserInputExpressionContext) GetParser() antlr.Parser { return s.parser }

func (s *UserInputExpressionContext) GetUserInputName() antlr.Token { return s.userInputName }

func (s *UserInputExpressionContext) SetUserInputName(v antlr.Token) { s.userInputName = v }

func (s *UserInputExpressionContext) AllQUESTION() []antlr.TerminalNode {
	return s.GetTokens(VariableParserQUESTION)
}

func (s *UserInputExpressionContext) QUESTION(i int) antlr.TerminalNode {
	return s.GetToken(VariableParserQUESTION, i)
}

func (s *UserInputExpressionContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(VariableParserIDENTIFIER, 0)
}

func (s *UserInputExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *UserInputExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *UserInputExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterUserInputExpression(s)
	}
}

func (s *UserInputExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitUserInputExpression(s)
	}
}

func (s *UserInputExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitUserInputExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) UserInputExpression() (localctx IUserInputExpressionContext) {
	localctx = NewUserInputExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 18, VariableParserRULE_userInputExpression)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(155)
		p.Match(VariableParserQUESTION)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(156)

		var _m = p.Match(VariableParserIDENTIFIER)

		localctx.(*UserInputExpressionContext).userInputName = _m
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(157)
		p.Match(VariableParserQUESTION)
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

// ITemplateExpressionContext is an interface to support dynamic dispatch.
type ITemplateExpressionContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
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
	PickFirst() IPickFirstContext
	SEMICOLON() antlr.TerminalNode
	DefaultValue() IDefaultValueContext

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
	p.RuleIndex = VariableParserRULE_templateExpression
	return p
}

func InitEmptyTemplateExpressionContext(p *TemplateExpressionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_templateExpression
}

func (*TemplateExpressionContext) IsTemplateExpressionContext() {}

func NewTemplateExpressionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *TemplateExpressionContext {
	var p = new(TemplateExpressionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_templateExpression

	return p
}

func (s *TemplateExpressionContext) GetParser() antlr.Parser { return s.parser }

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
	return s.GetToken(VariableParserDOT, 0)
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
	return s.GetToken(VariableParserLPAREN, 0)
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
	return s.GetToken(VariableParserRPAREN, 0)
}

func (s *TemplateExpressionContext) HASH_QUARTER() antlr.TerminalNode {
	return s.GetToken(VariableParserHASH_QUARTER, 0)
}

func (s *TemplateExpressionContext) HASH_YEAR() antlr.TerminalNode {
	return s.GetToken(VariableParserHASH_YEAR, 0)
}

func (s *TemplateExpressionContext) DOLLAR() antlr.TerminalNode {
	return s.GetToken(VariableParserDOLLAR, 0)
}

func (s *TemplateExpressionContext) HASH() antlr.TerminalNode {
	return s.GetToken(VariableParserHASH, 0)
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

func (s *TemplateExpressionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(VariableParserSEMICOLON, 0)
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

func (s *TemplateExpressionContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TemplateExpressionContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *TemplateExpressionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterTemplateExpression(s)
	}
}

func (s *TemplateExpressionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitTemplateExpression(s)
	}
}

func (s *TemplateExpressionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitTemplateExpression(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) TemplateExpression() (localctx ITemplateExpressionContext) {
	localctx = NewTemplateExpressionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 20, VariableParserRULE_templateExpression)
	var _la int

	p.SetState(179)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 12, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(159)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&61440) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(160)
			p.DataObject()
		}
		{
			p.SetState(161)
			p.Match(VariableParserDOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(162)
			p.DataObjectColumn()
		}
		{
			p.SetState(163)
			p.Match(VariableParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(164)
			p.TemplateCondition()
		}
		{
			p.SetState(165)
			p.Match(VariableParserRPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(167)
			_la = p.GetTokenStream().LA(1)

			if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&61440) != 0) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(168)
			p.DataObject()
		}
		{
			p.SetState(169)
			p.Match(VariableParserDOT)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(170)
			p.DataObjectColumn()
		}
		{
			p.SetState(171)
			p.Match(VariableParserLPAREN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(172)
			p.PickFirst()
		}
		p.SetState(175)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == VariableParserSEMICOLON {
			{
				p.SetState(173)
				p.Match(VariableParserSEMICOLON)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(174)
				p.DefaultValue()
			}

		}
		{
			p.SetState(177)
			p.Match(VariableParserRPAREN)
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
	p.RuleIndex = VariableParserRULE_templateCondition
	return p
}

func InitEmptyTemplateConditionContext(p *TemplateConditionContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_templateCondition
}

func (*TemplateConditionContext) IsTemplateConditionContext() {}

func NewTemplateConditionContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *TemplateConditionContext {
	var p = new(TemplateConditionContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_templateCondition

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

func (s *LookBackConditionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(VariableParserSEMICOLON, 0)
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

func (s *LookBackConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLookBackCondition(s)
	}
}

func (s *LookBackConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLookBackCondition(s)
	}
}

func (s *LookBackConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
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

func (s *DefaultValueConditionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(VariableParserSEMICOLON, 0)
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

func (s *DefaultValueConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterDefaultValueCondition(s)
	}
}

func (s *DefaultValueConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitDefaultValueCondition(s)
	}
}

func (s *DefaultValueConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitDefaultValueCondition(s)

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

func (s *LookupDataConditionContext) SEMICOLON() antlr.TerminalNode {
	return s.GetToken(VariableParserSEMICOLON, 0)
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

func (s *LookupDataConditionContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLookupDataCondition(s)
	}
}

func (s *LookupDataConditionContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLookupDataCondition(s)
	}
}

func (s *LookupDataConditionContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitLookupDataCondition(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) TemplateCondition() (localctx ITemplateConditionContext) {
	localctx = NewTemplateConditionContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 22, VariableParserRULE_templateCondition)
	var _la int

	p.SetState(196)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetTokenStream().LA(1) {
	case VariableParserLOOKUP_DATA:
		localctx = NewLookupDataConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(181)
			p.LookupData()
		}
		p.SetState(184)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == VariableParserSEMICOLON {
			{
				p.SetState(182)
				p.Match(VariableParserSEMICOLON)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(183)
				p.TemplateCondition()
			}

		}

	case VariableParserLOOK_BACK:
		localctx = NewLookBackConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(186)
			p.LookBack()
		}
		p.SetState(189)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == VariableParserSEMICOLON {
			{
				p.SetState(187)
				p.Match(VariableParserSEMICOLON)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(188)
				p.TemplateCondition()
			}

		}

	case VariableParserDEFAULT_VALUE:
		localctx = NewDefaultValueConditionContext(p, localctx)
		p.EnterOuterAlt(localctx, 3)
		{
			p.SetState(191)
			p.DefaultValue()
		}
		p.SetState(194)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == VariableParserSEMICOLON {
			{
				p.SetState(192)
				p.Match(VariableParserSEMICOLON)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}
			{
				p.SetState(193)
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
	p.RuleIndex = VariableParserRULE_dataObject
	return p
}

func InitEmptyDataObjectContext(p *DataObjectContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_dataObject
}

func (*DataObjectContext) IsDataObjectContext() {}

func NewDataObjectContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DataObjectContext {
	var p = new(DataObjectContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_dataObject

	return p
}

func (s *DataObjectContext) GetParser() antlr.Parser { return s.parser }

func (s *DataObjectContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(VariableParserIDENTIFIER, 0)
}

func (s *DataObjectContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DataObjectContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DataObjectContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterDataObject(s)
	}
}

func (s *DataObjectContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitDataObject(s)
	}
}

func (s *DataObjectContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitDataObject(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) DataObject() (localctx IDataObjectContext) {
	localctx = NewDataObjectContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 24, VariableParserRULE_dataObject)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(198)
		p.Match(VariableParserIDENTIFIER)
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
	p.RuleIndex = VariableParserRULE_dataObjectColumn
	return p
}

func InitEmptyDataObjectColumnContext(p *DataObjectColumnContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_dataObjectColumn
}

func (*DataObjectColumnContext) IsDataObjectColumnContext() {}

func NewDataObjectColumnContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DataObjectColumnContext {
	var p = new(DataObjectColumnContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_dataObjectColumn

	return p
}

func (s *DataObjectColumnContext) GetParser() antlr.Parser { return s.parser }

func (s *DataObjectColumnContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(VariableParserIDENTIFIER, 0)
}

func (s *DataObjectColumnContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DataObjectColumnContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DataObjectColumnContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterDataObjectColumn(s)
	}
}

func (s *DataObjectColumnContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitDataObjectColumn(s)
	}
}

func (s *DataObjectColumnContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitDataObjectColumn(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) DataObjectColumn() (localctx IDataObjectColumnContext) {
	localctx = NewDataObjectColumnContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 26, VariableParserRULE_dataObjectColumn)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(200)
		p.Match(VariableParserIDENTIFIER)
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

	// Get_filterValues returns the _filterValues rule contexts.
	Get_filterValues() IFilterValuesContext

	// Set_filterValues sets the _filterValues rule contexts.
	Set_filterValues(IFilterValuesContext)

	// GetFilterList returns the filterList rule context list.
	GetFilterList() []IFilterValuesContext

	// SetFilterList sets the filterList rule context list.
	SetFilterList([]IFilterValuesContext)

	// Getter signatures
	LOOKUP_DATA() antlr.TerminalNode
	AllFilterValues() []IFilterValuesContext
	FilterValues(i int) IFilterValuesContext
	AllCOMMA() []antlr.TerminalNode
	COMMA(i int) antlr.TerminalNode

	// IsLookupDataContext differentiates from other interfaces.
	IsLookupDataContext()
}

type LookupDataContext struct {
	antlr.BaseParserRuleContext
	parser        antlr.Parser
	_filterValues IFilterValuesContext
	filterList    []IFilterValuesContext
}

func NewEmptyLookupDataContext() *LookupDataContext {
	var p = new(LookupDataContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_lookupData
	return p
}

func InitEmptyLookupDataContext(p *LookupDataContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_lookupData
}

func (*LookupDataContext) IsLookupDataContext() {}

func NewLookupDataContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LookupDataContext {
	var p = new(LookupDataContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_lookupData

	return p
}

func (s *LookupDataContext) GetParser() antlr.Parser { return s.parser }

func (s *LookupDataContext) Get_filterValues() IFilterValuesContext { return s._filterValues }

func (s *LookupDataContext) Set_filterValues(v IFilterValuesContext) { s._filterValues = v }

func (s *LookupDataContext) GetFilterList() []IFilterValuesContext { return s.filterList }

func (s *LookupDataContext) SetFilterList(v []IFilterValuesContext) { s.filterList = v }

func (s *LookupDataContext) LOOKUP_DATA() antlr.TerminalNode {
	return s.GetToken(VariableParserLOOKUP_DATA, 0)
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
	return s.GetTokens(VariableParserCOMMA)
}

func (s *LookupDataContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(VariableParserCOMMA, i)
}

func (s *LookupDataContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LookupDataContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LookupDataContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLookupData(s)
	}
}

func (s *LookupDataContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLookupData(s)
	}
}

func (s *LookupDataContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitLookupData(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) LookupData() (localctx ILookupDataContext) {
	localctx = NewLookupDataContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 28, VariableParserRULE_lookupData)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(202)
		p.Match(VariableParserLOOKUP_DATA)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(203)

		var _x = p.FilterValues()

		localctx.(*LookupDataContext)._filterValues = _x
	}
	localctx.(*LookupDataContext).filterList = append(localctx.(*LookupDataContext).filterList, localctx.(*LookupDataContext)._filterValues)
	p.SetState(208)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == VariableParserCOMMA {
		{
			p.SetState(204)
			p.Match(VariableParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(205)

			var _x = p.FilterValues()

			localctx.(*LookupDataContext)._filterValues = _x
		}
		localctx.(*LookupDataContext).filterList = append(localctx.(*LookupDataContext).filterList, localctx.(*LookupDataContext)._filterValues)

		p.SetState(210)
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
	p.RuleIndex = VariableParserRULE_filterValues
	return p
}

func InitEmptyFilterValuesContext(p *FilterValuesContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_filterValues
}

func (*FilterValuesContext) IsFilterValuesContext() {}

func NewFilterValuesContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterValuesContext {
	var p = new(FilterValuesContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_filterValues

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
	return s.GetToken(VariableParserEQUAL, 0)
}

func (s *FilterValuesContext) NOT_EQUAL() antlr.TerminalNode {
	return s.GetToken(VariableParserNOT_EQUAL, 0)
}

func (s *FilterValuesContext) IN() antlr.TerminalNode {
	return s.GetToken(VariableParserIN, 0)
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
	return s.GetToken(VariableParserNOT, 0)
}

func (s *FilterValuesContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterValuesContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterValuesContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterFilterValues(s)
	}
}

func (s *FilterValuesContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitFilterValues(s)
	}
}

func (s *FilterValuesContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitFilterValues(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) FilterValues() (localctx IFilterValuesContext) {
	localctx = NewFilterValuesContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 30, VariableParserRULE_filterValues)
	var _la int

	p.SetState(222)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}

	switch p.GetInterpreter().AdaptivePredict(p.BaseParser, p.GetTokenStream(), 19, p.GetParserRuleContext()) {
	case 1:
		p.EnterOuterAlt(localctx, 1)
		{
			p.SetState(211)
			p.FilterCol()
		}
		{
			p.SetState(212)
			_la = p.GetTokenStream().LA(1)

			if !(_la == VariableParserEQUAL || _la == VariableParserNOT_EQUAL) {
				p.GetErrorHandler().RecoverInline(p)
			} else {
				p.GetErrorHandler().ReportMatch(p)
				p.Consume()
			}
		}
		{
			p.SetState(213)
			p.FilterColValue()
		}

	case 2:
		p.EnterOuterAlt(localctx, 2)
		{
			p.SetState(215)
			p.FilterCol()
		}
		p.SetState(217)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)

		if _la == VariableParserNOT {
			{
				p.SetState(216)
				p.Match(VariableParserNOT)
				if p.HasError() {
					// Recognition error - abort rule
					goto errorExit
				}
			}

		}
		{
			p.SetState(219)
			p.Match(VariableParserIN)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(220)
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
	p.RuleIndex = VariableParserRULE_filterCol
	return p
}

func InitEmptyFilterColContext(p *FilterColContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_filterCol
}

func (*FilterColContext) IsFilterColContext() {}

func NewFilterColContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterColContext {
	var p = new(FilterColContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_filterCol

	return p
}

func (s *FilterColContext) GetParser() antlr.Parser { return s.parser }

func (s *FilterColContext) IDENTIFIER() antlr.TerminalNode {
	return s.GetToken(VariableParserIDENTIFIER, 0)
}

func (s *FilterColContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterColContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterColContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterFilterCol(s)
	}
}

func (s *FilterColContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitFilterCol(s)
	}
}

func (s *FilterColContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitFilterCol(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) FilterCol() (localctx IFilterColContext) {
	localctx = NewFilterColContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 32, VariableParserRULE_filterCol)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(224)
		p.Match(VariableParserIDENTIFIER)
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
	p.RuleIndex = VariableParserRULE_filterColValue
	return p
}

func InitEmptyFilterColValueContext(p *FilterColValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_filterColValue
}

func (*FilterColValueContext) IsFilterColValueContext() {}

func NewFilterColValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterColValueContext {
	var p = new(FilterColValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_filterColValue

	return p
}

func (s *FilterColValueContext) GetParser() antlr.Parser { return s.parser }

func (s *FilterColValueContext) STRING() antlr.TerminalNode {
	return s.GetToken(VariableParserSTRING, 0)
}

func (s *FilterColValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterColValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterColValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterFilterColValue(s)
	}
}

func (s *FilterColValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitFilterColValue(s)
	}
}

func (s *FilterColValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitFilterColValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) FilterColValue() (localctx IFilterColValueContext) {
	localctx = NewFilterColValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 34, VariableParserRULE_filterColValue)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(226)
		p.Match(VariableParserSTRING)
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
	p.RuleIndex = VariableParserRULE_filterInColValue
	return p
}

func InitEmptyFilterInColValueContext(p *FilterInColValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_filterInColValue
}

func (*FilterInColValueContext) IsFilterInColValueContext() {}

func NewFilterInColValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterInColValueContext {
	var p = new(FilterInColValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_filterInColValue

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
	return s.GetToken(VariableParserLBRACKET, 0)
}

func (s *FilterInColValueContext) RBRACKET() antlr.TerminalNode {
	return s.GetToken(VariableParserRBRACKET, 0)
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
	return s.GetTokens(VariableParserCOMMA)
}

func (s *FilterInColValueContext) COMMA(i int) antlr.TerminalNode {
	return s.GetToken(VariableParserCOMMA, i)
}

func (s *FilterInColValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterInColValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterInColValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterFilterInColValue(s)
	}
}

func (s *FilterInColValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitFilterInColValue(s)
	}
}

func (s *FilterInColValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitFilterInColValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) FilterInColValue() (localctx IFilterInColValueContext) {
	localctx = NewFilterInColValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 36, VariableParserRULE_filterInColValue)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(228)
		p.Match(VariableParserLBRACKET)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(229)

		var _x = p.FilterColListValue()

		localctx.(*FilterInColValueContext)._filterColListValue = _x
	}
	localctx.(*FilterInColValueContext).filterValueList = append(localctx.(*FilterInColValueContext).filterValueList, localctx.(*FilterInColValueContext)._filterColListValue)
	p.SetState(234)
	p.GetErrorHandler().Sync(p)
	if p.HasError() {
		goto errorExit
	}
	_la = p.GetTokenStream().LA(1)

	for _la == VariableParserCOMMA {
		{
			p.SetState(230)
			p.Match(VariableParserCOMMA)
			if p.HasError() {
				// Recognition error - abort rule
				goto errorExit
			}
		}
		{
			p.SetState(231)

			var _x = p.FilterColListValue()

			localctx.(*FilterInColValueContext)._filterColListValue = _x
		}
		localctx.(*FilterInColValueContext).filterValueList = append(localctx.(*FilterInColValueContext).filterValueList, localctx.(*FilterInColValueContext)._filterColListValue)

		p.SetState(236)
		p.GetErrorHandler().Sync(p)
		if p.HasError() {
			goto errorExit
		}
		_la = p.GetTokenStream().LA(1)
	}
	{
		p.SetState(237)
		p.Match(VariableParserRBRACKET)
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
	p.RuleIndex = VariableParserRULE_filterColListValue
	return p
}

func InitEmptyFilterColListValueContext(p *FilterColListValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_filterColListValue
}

func (*FilterColListValueContext) IsFilterColListValueContext() {}

func NewFilterColListValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *FilterColListValueContext {
	var p = new(FilterColListValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_filterColListValue

	return p
}

func (s *FilterColListValueContext) GetParser() antlr.Parser { return s.parser }

func (s *FilterColListValueContext) STRING() antlr.TerminalNode {
	return s.GetToken(VariableParserSTRING, 0)
}

func (s *FilterColListValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *FilterColListValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *FilterColListValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterFilterColListValue(s)
	}
}

func (s *FilterColListValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitFilterColListValue(s)
	}
}

func (s *FilterColListValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitFilterColListValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) FilterColListValue() (localctx IFilterColListValueContext) {
	localctx = NewFilterColListValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 38, VariableParserRULE_filterColListValue)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(239)
		p.Match(VariableParserSTRING)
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
	p.RuleIndex = VariableParserRULE_lookBack
	return p
}

func InitEmptyLookBackContext(p *LookBackContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_lookBack
}

func (*LookBackContext) IsLookBackContext() {}

func NewLookBackContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LookBackContext {
	var p = new(LookBackContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_lookBack

	return p
}

func (s *LookBackContext) GetParser() antlr.Parser { return s.parser }

func (s *LookBackContext) LOOK_BACK() antlr.TerminalNode {
	return s.GetToken(VariableParserLOOK_BACK, 0)
}

func (s *LookBackContext) EQUAL() antlr.TerminalNode {
	return s.GetToken(VariableParserEQUAL, 0)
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
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLookBack(s)
	}
}

func (s *LookBackContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLookBack(s)
	}
}

func (s *LookBackContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitLookBack(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) LookBack() (localctx ILookBackContext) {
	localctx = NewLookBackContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 40, VariableParserRULE_lookBack)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(241)
		p.Match(VariableParserLOOK_BACK)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(242)
		p.Match(VariableParserEQUAL)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(243)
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
	p.RuleIndex = VariableParserRULE_lookupBackValue
	return p
}

func InitEmptyLookupBackValueContext(p *LookupBackValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_lookupBackValue
}

func (*LookupBackValueContext) IsLookupBackValueContext() {}

func NewLookupBackValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *LookupBackValueContext {
	var p = new(LookupBackValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_lookupBackValue

	return p
}

func (s *LookupBackValueContext) GetParser() antlr.Parser { return s.parser }

func (s *LookupBackValueContext) NUMBER() antlr.TerminalNode {
	return s.GetToken(VariableParserNUMBER, 0)
}

func (s *LookupBackValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *LookupBackValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *LookupBackValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterLookupBackValue(s)
	}
}

func (s *LookupBackValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitLookupBackValue(s)
	}
}

func (s *LookupBackValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitLookupBackValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) LookupBackValue() (localctx ILookupBackValueContext) {
	localctx = NewLookupBackValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 42, VariableParserRULE_lookupBackValue)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(245)
		p.Match(VariableParserNUMBER)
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
	p.RuleIndex = VariableParserRULE_pickFirst
	return p
}

func InitEmptyPickFirstContext(p *PickFirstContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_pickFirst
}

func (*PickFirstContext) IsPickFirstContext() {}

func NewPickFirstContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *PickFirstContext {
	var p = new(PickFirstContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_pickFirst

	return p
}

func (s *PickFirstContext) GetParser() antlr.Parser { return s.parser }

func (s *PickFirstContext) PICK_FIRST() antlr.TerminalNode {
	return s.GetToken(VariableParserPICK_FIRST, 0)
}

func (s *PickFirstContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PickFirstContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *PickFirstContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterPickFirst(s)
	}
}

func (s *PickFirstContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitPickFirst(s)
	}
}

func (s *PickFirstContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitPickFirst(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) PickFirst() (localctx IPickFirstContext) {
	localctx = NewPickFirstContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 44, VariableParserRULE_pickFirst)
	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(247)
		p.Match(VariableParserPICK_FIRST)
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
	COMMA() antlr.TerminalNode
	STRING() antlr.TerminalNode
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
	p.RuleIndex = VariableParserRULE_defaultValue
	return p
}

func InitEmptyDefaultValueContext(p *DefaultValueContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = VariableParserRULE_defaultValue
}

func (*DefaultValueContext) IsDefaultValueContext() {}

func NewDefaultValueContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *DefaultValueContext {
	var p = new(DefaultValueContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = VariableParserRULE_defaultValue

	return p
}

func (s *DefaultValueContext) GetParser() antlr.Parser { return s.parser }

func (s *DefaultValueContext) GetValue() antlr.Token { return s.value }

func (s *DefaultValueContext) GetDataType() antlr.Token { return s.dataType }

func (s *DefaultValueContext) SetValue(v antlr.Token) { s.value = v }

func (s *DefaultValueContext) SetDataType(v antlr.Token) { s.dataType = v }

func (s *DefaultValueContext) DEFAULT_VALUE() antlr.TerminalNode {
	return s.GetToken(VariableParserDEFAULT_VALUE, 0)
}

func (s *DefaultValueContext) COMMA() antlr.TerminalNode {
	return s.GetToken(VariableParserCOMMA, 0)
}

func (s *DefaultValueContext) STRING() antlr.TerminalNode {
	return s.GetToken(VariableParserSTRING, 0)
}

func (s *DefaultValueContext) INT() antlr.TerminalNode {
	return s.GetToken(VariableParserINT, 0)
}

func (s *DefaultValueContext) STR() antlr.TerminalNode {
	return s.GetToken(VariableParserSTR, 0)
}

func (s *DefaultValueContext) DEC() antlr.TerminalNode {
	return s.GetToken(VariableParserDEC, 0)
}

func (s *DefaultValueContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *DefaultValueContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *DefaultValueContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.EnterDefaultValue(s)
	}
}

func (s *DefaultValueContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(VariableParserListener); ok {
		listenerT.ExitDefaultValue(s)
	}
}

func (s *DefaultValueContext) Accept(visitor antlr.ParseTreeVisitor) interface{} {
	switch t := visitor.(type) {
	case VariableParserVisitor:
		return t.VisitDefaultValue(s)

	default:
		return t.VisitChildren(s)
	}
}

func (p *VariableParser) DefaultValue() (localctx IDefaultValueContext) {
	localctx = NewDefaultValueContext(p, p.GetParserRuleContext(), p.GetState())
	p.EnterRule(localctx, 46, VariableParserRULE_defaultValue)
	var _la int

	p.EnterOuterAlt(localctx, 1)
	{
		p.SetState(249)
		p.Match(VariableParserDEFAULT_VALUE)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(250)

		var _m = p.Match(VariableParserSTRING)

		localctx.(*DefaultValueContext).value = _m
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(251)
		p.Match(VariableParserCOMMA)
		if p.HasError() {
			// Recognition error - abort rule
			goto errorExit
		}
	}
	{
		p.SetState(252)

		var _lt = p.GetTokenStream().LT(1)

		localctx.(*DefaultValueContext).dataType = _lt

		_la = p.GetTokenStream().LA(1)

		if !((int64(_la) & ^0x3f) == 0 && ((int64(1)<<_la)&123145302310912) != 0) {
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

func (p *VariableParser) Sempred(localctx antlr.RuleContext, ruleIndex, predIndex int) bool {
	switch ruleIndex {
	case 1:
		var t *ExpressionContext = nil
		if localctx != nil {
			t = localctx.(*ExpressionContext)
		}
		return p.Expression_Sempred(t, predIndex)

	case 5:
		var t *LogicalExpressionContext = nil
		if localctx != nil {
			t = localctx.(*LogicalExpressionContext)
		}
		return p.LogicalExpression_Sempred(t, predIndex)

	default:
		panic("No predicate with index: " + fmt.Sprint(ruleIndex))
	}
}

func (p *VariableParser) Expression_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	switch predIndex {
	case 0:
		return p.Precpred(p.GetParserRuleContext(), 7)

	case 1:
		return p.Precpred(p.GetParserRuleContext(), 6)

	case 2:
		return p.Precpred(p.GetParserRuleContext(), 5)

	case 3:
		return p.Precpred(p.GetParserRuleContext(), 4)

	case 4:
		return p.Precpred(p.GetParserRuleContext(), 2)

	default:
		panic("No predicate with index: " + fmt.Sprint(predIndex))
	}
}

func (p *VariableParser) LogicalExpression_Sempred(localctx antlr.RuleContext, predIndex int) bool {
	switch predIndex {
	case 5:
		return p.Precpred(p.GetParserRuleContext(), 3)

	case 6:
		return p.Precpred(p.GetParserRuleContext(), 2)

	default:
		panic("No predicate with index: " + fmt.Sprint(predIndex))
	}
}
