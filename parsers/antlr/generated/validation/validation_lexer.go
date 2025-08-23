// Code generated from ValidationLexer.g4 by ANTLR 4.13.2. DO NOT EDIT.

package validation

import (
	"fmt"
	"github.com/antlr4-go/antlr/v4"
	"sync"
	"unicode"
)

// Suppress unused import error
var _ = fmt.Printf
var _ = sync.Once{}
var _ = unicode.IsLetter

type ValidationLexer struct {
	*antlr.BaseLexer
	channelNames []string
	modeNames    []string
	// TODO: EOF string
}

var ValidationLexerLexerStaticData struct {
	once                   sync.Once
	serializedATN          []int32
	ChannelNames           []string
	ModeNames              []string
	LiteralNames           []string
	SymbolicNames          []string
	RuleNames              []string
	PredictionContextCache *antlr.PredictionContextCache
	atn                    *antlr.ATN
	decisionToDFA          []*antlr.DFA
}

func validationlexerLexerInit() {
	staticData := &ValidationLexerLexerStaticData
	staticData.ChannelNames = []string{
		"DEFAULT_TOKEN_CHANNEL", "HIDDEN",
	}
	staticData.ModeNames = []string{
		"DEFAULT_MODE",
	}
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
		"LPAREN", "RPAREN", "COMMA", "DOT", "PLUS", "MINUS", "MULTIPLY", "DIVIDE",
		"EQ", "NEQ", "GT", "LT", "GTE", "LTE", "EQUAL_TO", "STRING_TYPE", "INTEGER_TYPE",
		"BOOLEAN_TYPE", "DATE_TYPE", "DOUBLE_TYPE", "LONG_TYPE", "CHECK_TYPE",
		"THRESHOLD", "AND", "OR", "AT_AT", "LETTER", "DIGIT", "DECIMAL_DIGITS",
		"IDENTIFIER", "NUMBER", "STRING", "WS", "LINE_COMMENT", "COMMENT",
	}
	staticData.PredictionContextCache = antlr.NewPredictionContextCache()
	staticData.serializedATN = []int32{
		4, 0, 32, 270, 6, -1, 2, 0, 7, 0, 2, 1, 7, 1, 2, 2, 7, 2, 2, 3, 7, 3, 2,
		4, 7, 4, 2, 5, 7, 5, 2, 6, 7, 6, 2, 7, 7, 7, 2, 8, 7, 8, 2, 9, 7, 9, 2,
		10, 7, 10, 2, 11, 7, 11, 2, 12, 7, 12, 2, 13, 7, 13, 2, 14, 7, 14, 2, 15,
		7, 15, 2, 16, 7, 16, 2, 17, 7, 17, 2, 18, 7, 18, 2, 19, 7, 19, 2, 20, 7,
		20, 2, 21, 7, 21, 2, 22, 7, 22, 2, 23, 7, 23, 2, 24, 7, 24, 2, 25, 7, 25,
		2, 26, 7, 26, 2, 27, 7, 27, 2, 28, 7, 28, 2, 29, 7, 29, 2, 30, 7, 30, 2,
		31, 7, 31, 2, 32, 7, 32, 2, 33, 7, 33, 2, 34, 7, 34, 1, 0, 1, 0, 1, 1,
		1, 1, 1, 2, 1, 2, 1, 3, 1, 3, 1, 4, 1, 4, 1, 5, 1, 5, 1, 6, 1, 6, 1, 7,
		1, 7, 1, 8, 1, 8, 1, 9, 1, 9, 1, 9, 1, 10, 1, 10, 1, 11, 1, 11, 1, 12,
		1, 12, 1, 12, 1, 13, 1, 13, 1, 13, 1, 14, 1, 14, 1, 14, 1, 15, 1, 15, 1,
		15, 1, 15, 1, 15, 1, 15, 1, 15, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16, 1, 16,
		1, 16, 1, 16, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1, 17, 1,
		18, 1, 18, 1, 18, 1, 18, 1, 18, 1, 19, 1, 19, 1, 19, 1, 19, 1, 19, 1, 19,
		1, 19, 1, 20, 1, 20, 1, 20, 1, 20, 1, 20, 1, 21, 1, 21, 1, 21, 1, 21, 1,
		21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 21, 1, 22, 1, 22, 1, 22, 1, 22,
		1, 22, 1, 22, 1, 22, 1, 22, 1, 22, 1, 22, 1, 23, 1, 23, 1, 23, 1, 23, 1,
		24, 1, 24, 1, 24, 1, 25, 1, 25, 1, 25, 1, 26, 1, 26, 1, 27, 1, 27, 1, 28,
		4, 28, 182, 8, 28, 11, 28, 12, 28, 183, 1, 28, 1, 28, 5, 28, 188, 8, 28,
		10, 28, 12, 28, 191, 9, 28, 1, 28, 1, 28, 4, 28, 195, 8, 28, 11, 28, 12,
		28, 196, 1, 28, 4, 28, 200, 8, 28, 11, 28, 12, 28, 201, 3, 28, 204, 8,
		28, 1, 29, 1, 29, 1, 29, 1, 29, 5, 29, 210, 8, 29, 10, 29, 12, 29, 213,
		9, 29, 1, 30, 1, 30, 1, 31, 1, 31, 1, 31, 1, 31, 5, 31, 221, 8, 31, 10,
		31, 12, 31, 224, 9, 31, 1, 31, 1, 31, 1, 31, 1, 31, 1, 31, 5, 31, 231,
		8, 31, 10, 31, 12, 31, 234, 9, 31, 1, 31, 3, 31, 237, 8, 31, 1, 32, 4,
		32, 240, 8, 32, 11, 32, 12, 32, 241, 1, 32, 1, 32, 1, 33, 1, 33, 1, 33,
		1, 33, 5, 33, 250, 8, 33, 10, 33, 12, 33, 253, 9, 33, 1, 33, 1, 33, 1,
		34, 1, 34, 1, 34, 1, 34, 5, 34, 261, 8, 34, 10, 34, 12, 34, 264, 9, 34,
		1, 34, 1, 34, 1, 34, 1, 34, 1, 34, 1, 262, 0, 35, 1, 1, 3, 2, 5, 3, 7,
		4, 9, 5, 11, 6, 13, 7, 15, 8, 17, 9, 19, 10, 21, 11, 23, 12, 25, 13, 27,
		14, 29, 15, 31, 16, 33, 17, 35, 18, 37, 19, 39, 20, 41, 21, 43, 22, 45,
		23, 47, 24, 49, 25, 51, 26, 53, 0, 55, 0, 57, 0, 59, 27, 61, 28, 63, 29,
		65, 30, 67, 31, 69, 32, 1, 0, 24, 2, 0, 83, 83, 115, 115, 2, 0, 84, 84,
		116, 116, 2, 0, 82, 82, 114, 114, 2, 0, 73, 73, 105, 105, 2, 0, 78, 78,
		110, 110, 2, 0, 71, 71, 103, 103, 2, 0, 69, 69, 101, 101, 2, 0, 66, 66,
		98, 98, 2, 0, 79, 79, 111, 111, 2, 0, 76, 76, 108, 108, 2, 0, 65, 65, 97,
		97, 2, 0, 68, 68, 100, 100, 2, 0, 85, 85, 117, 117, 2, 0, 67, 67, 99, 99,
		2, 0, 72, 72, 104, 104, 2, 0, 75, 75, 107, 107, 2, 0, 89, 89, 121, 121,
		2, 0, 80, 80, 112, 112, 2, 0, 65, 90, 97, 122, 1, 0, 48, 57, 2, 0, 39,
		39, 92, 92, 2, 0, 34, 34, 92, 92, 3, 0, 9, 10, 12, 13, 32, 32, 2, 0, 10,
		10, 13, 13, 283, 0, 1, 1, 0, 0, 0, 0, 3, 1, 0, 0, 0, 0, 5, 1, 0, 0, 0,
		0, 7, 1, 0, 0, 0, 0, 9, 1, 0, 0, 0, 0, 11, 1, 0, 0, 0, 0, 13, 1, 0, 0,
		0, 0, 15, 1, 0, 0, 0, 0, 17, 1, 0, 0, 0, 0, 19, 1, 0, 0, 0, 0, 21, 1, 0,
		0, 0, 0, 23, 1, 0, 0, 0, 0, 25, 1, 0, 0, 0, 0, 27, 1, 0, 0, 0, 0, 29, 1,
		0, 0, 0, 0, 31, 1, 0, 0, 0, 0, 33, 1, 0, 0, 0, 0, 35, 1, 0, 0, 0, 0, 37,
		1, 0, 0, 0, 0, 39, 1, 0, 0, 0, 0, 41, 1, 0, 0, 0, 0, 43, 1, 0, 0, 0, 0,
		45, 1, 0, 0, 0, 0, 47, 1, 0, 0, 0, 0, 49, 1, 0, 0, 0, 0, 51, 1, 0, 0, 0,
		0, 59, 1, 0, 0, 0, 0, 61, 1, 0, 0, 0, 0, 63, 1, 0, 0, 0, 0, 65, 1, 0, 0,
		0, 0, 67, 1, 0, 0, 0, 0, 69, 1, 0, 0, 0, 1, 71, 1, 0, 0, 0, 3, 73, 1, 0,
		0, 0, 5, 75, 1, 0, 0, 0, 7, 77, 1, 0, 0, 0, 9, 79, 1, 0, 0, 0, 11, 81,
		1, 0, 0, 0, 13, 83, 1, 0, 0, 0, 15, 85, 1, 0, 0, 0, 17, 87, 1, 0, 0, 0,
		19, 89, 1, 0, 0, 0, 21, 92, 1, 0, 0, 0, 23, 94, 1, 0, 0, 0, 25, 96, 1,
		0, 0, 0, 27, 99, 1, 0, 0, 0, 29, 102, 1, 0, 0, 0, 31, 105, 1, 0, 0, 0,
		33, 112, 1, 0, 0, 0, 35, 120, 1, 0, 0, 0, 37, 128, 1, 0, 0, 0, 39, 133,
		1, 0, 0, 0, 41, 140, 1, 0, 0, 0, 43, 145, 1, 0, 0, 0, 45, 156, 1, 0, 0,
		0, 47, 166, 1, 0, 0, 0, 49, 170, 1, 0, 0, 0, 51, 173, 1, 0, 0, 0, 53, 176,
		1, 0, 0, 0, 55, 178, 1, 0, 0, 0, 57, 203, 1, 0, 0, 0, 59, 205, 1, 0, 0,
		0, 61, 214, 1, 0, 0, 0, 63, 236, 1, 0, 0, 0, 65, 239, 1, 0, 0, 0, 67, 245,
		1, 0, 0, 0, 69, 256, 1, 0, 0, 0, 71, 72, 5, 40, 0, 0, 72, 2, 1, 0, 0, 0,
		73, 74, 5, 41, 0, 0, 74, 4, 1, 0, 0, 0, 75, 76, 5, 44, 0, 0, 76, 6, 1,
		0, 0, 0, 77, 78, 5, 46, 0, 0, 78, 8, 1, 0, 0, 0, 79, 80, 5, 43, 0, 0, 80,
		10, 1, 0, 0, 0, 81, 82, 5, 45, 0, 0, 82, 12, 1, 0, 0, 0, 83, 84, 5, 42,
		0, 0, 84, 14, 1, 0, 0, 0, 85, 86, 5, 47, 0, 0, 86, 16, 1, 0, 0, 0, 87,
		88, 5, 61, 0, 0, 88, 18, 1, 0, 0, 0, 89, 90, 5, 33, 0, 0, 90, 91, 5, 61,
		0, 0, 91, 20, 1, 0, 0, 0, 92, 93, 5, 62, 0, 0, 93, 22, 1, 0, 0, 0, 94,
		95, 5, 60, 0, 0, 95, 24, 1, 0, 0, 0, 96, 97, 5, 62, 0, 0, 97, 98, 5, 61,
		0, 0, 98, 26, 1, 0, 0, 0, 99, 100, 5, 60, 0, 0, 100, 101, 5, 61, 0, 0,
		101, 28, 1, 0, 0, 0, 102, 103, 5, 61, 0, 0, 103, 104, 5, 61, 0, 0, 104,
		30, 1, 0, 0, 0, 105, 106, 7, 0, 0, 0, 106, 107, 7, 1, 0, 0, 107, 108, 7,
		2, 0, 0, 108, 109, 7, 3, 0, 0, 109, 110, 7, 4, 0, 0, 110, 111, 7, 5, 0,
		0, 111, 32, 1, 0, 0, 0, 112, 113, 7, 3, 0, 0, 113, 114, 7, 4, 0, 0, 114,
		115, 7, 1, 0, 0, 115, 116, 7, 6, 0, 0, 116, 117, 7, 5, 0, 0, 117, 118,
		7, 6, 0, 0, 118, 119, 7, 2, 0, 0, 119, 34, 1, 0, 0, 0, 120, 121, 7, 7,
		0, 0, 121, 122, 7, 8, 0, 0, 122, 123, 7, 8, 0, 0, 123, 124, 7, 9, 0, 0,
		124, 125, 7, 6, 0, 0, 125, 126, 7, 10, 0, 0, 126, 127, 7, 4, 0, 0, 127,
		36, 1, 0, 0, 0, 128, 129, 7, 11, 0, 0, 129, 130, 7, 10, 0, 0, 130, 131,
		7, 1, 0, 0, 131, 132, 7, 6, 0, 0, 132, 38, 1, 0, 0, 0, 133, 134, 7, 11,
		0, 0, 134, 135, 7, 8, 0, 0, 135, 136, 7, 12, 0, 0, 136, 137, 7, 7, 0, 0,
		137, 138, 7, 9, 0, 0, 138, 139, 7, 6, 0, 0, 139, 40, 1, 0, 0, 0, 140, 141,
		7, 9, 0, 0, 141, 142, 7, 8, 0, 0, 142, 143, 7, 4, 0, 0, 143, 144, 7, 5,
		0, 0, 144, 42, 1, 0, 0, 0, 145, 146, 7, 13, 0, 0, 146, 147, 7, 14, 0, 0,
		147, 148, 7, 6, 0, 0, 148, 149, 7, 13, 0, 0, 149, 150, 7, 15, 0, 0, 150,
		151, 5, 95, 0, 0, 151, 152, 7, 1, 0, 0, 152, 153, 7, 16, 0, 0, 153, 154,
		7, 17, 0, 0, 154, 155, 7, 6, 0, 0, 155, 44, 1, 0, 0, 0, 156, 157, 7, 1,
		0, 0, 157, 158, 7, 14, 0, 0, 158, 159, 7, 2, 0, 0, 159, 160, 7, 6, 0, 0,
		160, 161, 7, 0, 0, 0, 161, 162, 7, 14, 0, 0, 162, 163, 7, 8, 0, 0, 163,
		164, 7, 9, 0, 0, 164, 165, 7, 11, 0, 0, 165, 46, 1, 0, 0, 0, 166, 167,
		7, 10, 0, 0, 167, 168, 7, 4, 0, 0, 168, 169, 7, 11, 0, 0, 169, 48, 1, 0,
		0, 0, 170, 171, 7, 8, 0, 0, 171, 172, 7, 2, 0, 0, 172, 50, 1, 0, 0, 0,
		173, 174, 5, 64, 0, 0, 174, 175, 5, 64, 0, 0, 175, 52, 1, 0, 0, 0, 176,
		177, 7, 18, 0, 0, 177, 54, 1, 0, 0, 0, 178, 179, 7, 19, 0, 0, 179, 56,
		1, 0, 0, 0, 180, 182, 3, 55, 27, 0, 181, 180, 1, 0, 0, 0, 182, 183, 1,
		0, 0, 0, 183, 181, 1, 0, 0, 0, 183, 184, 1, 0, 0, 0, 184, 185, 1, 0, 0,
		0, 185, 189, 5, 46, 0, 0, 186, 188, 3, 55, 27, 0, 187, 186, 1, 0, 0, 0,
		188, 191, 1, 0, 0, 0, 189, 187, 1, 0, 0, 0, 189, 190, 1, 0, 0, 0, 190,
		204, 1, 0, 0, 0, 191, 189, 1, 0, 0, 0, 192, 194, 5, 46, 0, 0, 193, 195,
		3, 55, 27, 0, 194, 193, 1, 0, 0, 0, 195, 196, 1, 0, 0, 0, 196, 194, 1,
		0, 0, 0, 196, 197, 1, 0, 0, 0, 197, 204, 1, 0, 0, 0, 198, 200, 3, 55, 27,
		0, 199, 198, 1, 0, 0, 0, 200, 201, 1, 0, 0, 0, 201, 199, 1, 0, 0, 0, 201,
		202, 1, 0, 0, 0, 202, 204, 1, 0, 0, 0, 203, 181, 1, 0, 0, 0, 203, 192,
		1, 0, 0, 0, 203, 199, 1, 0, 0, 0, 204, 58, 1, 0, 0, 0, 205, 211, 3, 53,
		26, 0, 206, 210, 3, 53, 26, 0, 207, 210, 3, 55, 27, 0, 208, 210, 5, 95,
		0, 0, 209, 206, 1, 0, 0, 0, 209, 207, 1, 0, 0, 0, 209, 208, 1, 0, 0, 0,
		210, 213, 1, 0, 0, 0, 211, 209, 1, 0, 0, 0, 211, 212, 1, 0, 0, 0, 212,
		60, 1, 0, 0, 0, 213, 211, 1, 0, 0, 0, 214, 215, 3, 57, 28, 0, 215, 62,
		1, 0, 0, 0, 216, 222, 5, 39, 0, 0, 217, 221, 8, 20, 0, 0, 218, 219, 5,
		92, 0, 0, 219, 221, 9, 0, 0, 0, 220, 217, 1, 0, 0, 0, 220, 218, 1, 0, 0,
		0, 221, 224, 1, 0, 0, 0, 222, 220, 1, 0, 0, 0, 222, 223, 1, 0, 0, 0, 223,
		225, 1, 0, 0, 0, 224, 222, 1, 0, 0, 0, 225, 237, 5, 39, 0, 0, 226, 232,
		5, 34, 0, 0, 227, 231, 8, 21, 0, 0, 228, 229, 5, 92, 0, 0, 229, 231, 9,
		0, 0, 0, 230, 227, 1, 0, 0, 0, 230, 228, 1, 0, 0, 0, 231, 234, 1, 0, 0,
		0, 232, 230, 1, 0, 0, 0, 232, 233, 1, 0, 0, 0, 233, 235, 1, 0, 0, 0, 234,
		232, 1, 0, 0, 0, 235, 237, 5, 34, 0, 0, 236, 216, 1, 0, 0, 0, 236, 226,
		1, 0, 0, 0, 237, 64, 1, 0, 0, 0, 238, 240, 7, 22, 0, 0, 239, 238, 1, 0,
		0, 0, 240, 241, 1, 0, 0, 0, 241, 239, 1, 0, 0, 0, 241, 242, 1, 0, 0, 0,
		242, 243, 1, 0, 0, 0, 243, 244, 6, 32, 0, 0, 244, 66, 1, 0, 0, 0, 245,
		246, 5, 47, 0, 0, 246, 247, 5, 47, 0, 0, 247, 251, 1, 0, 0, 0, 248, 250,
		8, 23, 0, 0, 249, 248, 1, 0, 0, 0, 250, 253, 1, 0, 0, 0, 251, 249, 1, 0,
		0, 0, 251, 252, 1, 0, 0, 0, 252, 254, 1, 0, 0, 0, 253, 251, 1, 0, 0, 0,
		254, 255, 6, 33, 1, 0, 255, 68, 1, 0, 0, 0, 256, 257, 5, 47, 0, 0, 257,
		258, 5, 42, 0, 0, 258, 262, 1, 0, 0, 0, 259, 261, 9, 0, 0, 0, 260, 259,
		1, 0, 0, 0, 261, 264, 1, 0, 0, 0, 262, 263, 1, 0, 0, 0, 262, 260, 1, 0,
		0, 0, 263, 265, 1, 0, 0, 0, 264, 262, 1, 0, 0, 0, 265, 266, 5, 42, 0, 0,
		266, 267, 5, 47, 0, 0, 267, 268, 1, 0, 0, 0, 268, 269, 6, 34, 1, 0, 269,
		70, 1, 0, 0, 0, 16, 0, 183, 189, 196, 201, 203, 209, 211, 220, 222, 230,
		232, 236, 241, 251, 262, 2, 6, 0, 0, 0, 1, 0,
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

// ValidationLexerInit initializes any static state used to implement ValidationLexer. By default the
// static state used to implement the lexer is lazily initialized during the first call to
// NewValidationLexer(). You can call this function if you wish to initialize the static state ahead
// of time.
func ValidationLexerInit() {
	staticData := &ValidationLexerLexerStaticData
	staticData.once.Do(validationlexerLexerInit)
}

// NewValidationLexer produces a new lexer instance for the optional input antlr.CharStream.
func NewValidationLexer(input antlr.CharStream) *ValidationLexer {
	ValidationLexerInit()
	l := new(ValidationLexer)
	l.BaseLexer = antlr.NewBaseLexer(input)
	staticData := &ValidationLexerLexerStaticData
	l.Interpreter = antlr.NewLexerATNSimulator(l, staticData.atn, staticData.decisionToDFA, staticData.PredictionContextCache)
	l.channelNames = staticData.ChannelNames
	l.modeNames = staticData.ModeNames
	l.RuleNames = staticData.RuleNames
	l.LiteralNames = staticData.LiteralNames
	l.SymbolicNames = staticData.SymbolicNames
	l.GrammarFileName = "ValidationLexer.g4"
	// TODO: l.EOF = antlr.TokenEOF

	return l
}

// ValidationLexer tokens.
const (
	ValidationLexerLPAREN       = 1
	ValidationLexerRPAREN       = 2
	ValidationLexerCOMMA        = 3
	ValidationLexerDOT          = 4
	ValidationLexerPLUS         = 5
	ValidationLexerMINUS        = 6
	ValidationLexerMULTIPLY     = 7
	ValidationLexerDIVIDE       = 8
	ValidationLexerEQ           = 9
	ValidationLexerNEQ          = 10
	ValidationLexerGT           = 11
	ValidationLexerLT           = 12
	ValidationLexerGTE          = 13
	ValidationLexerLTE          = 14
	ValidationLexerEQUAL_TO     = 15
	ValidationLexerSTRING_TYPE  = 16
	ValidationLexerINTEGER_TYPE = 17
	ValidationLexerBOOLEAN_TYPE = 18
	ValidationLexerDATE_TYPE    = 19
	ValidationLexerDOUBLE_TYPE  = 20
	ValidationLexerLONG_TYPE    = 21
	ValidationLexerCHECK_TYPE   = 22
	ValidationLexerTHRESHOLD    = 23
	ValidationLexerAND          = 24
	ValidationLexerOR           = 25
	ValidationLexerAT_AT        = 26
	ValidationLexerIDENTIFIER   = 27
	ValidationLexerNUMBER       = 28
	ValidationLexerSTRING       = 29
	ValidationLexerWS           = 30
	ValidationLexerLINE_COMMENT = 31
	ValidationLexerCOMMENT      = 32
)
