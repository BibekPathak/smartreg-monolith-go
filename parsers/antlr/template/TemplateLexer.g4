lexer grammar TemplateLexer;

HASH_QUARTER: 'Q#';
HASH_YEAR: 'Y#';
DOLLAR: '$$';
HASH: '##';
DOLLAR_HASH: '$#';
AT_AT: '@@';
HASH_AT: '#@';
QUARTER_AT: 'Q@';
YEAR_AT: 'Y@';
LPAREN: '{';
RPAREN: '}';
DOT: '.';
EQUAL: '=';
NOT_EQUAL: '!=';
COMMA: ',';
QUOTE: '\'';
SEMICOLON: ';';
TILDA_TILDA: '~~';
TILDA_EXCLAIMATION: '~!';
LBRACKET : '(';
RBRACKET : ')';
IN : 'IN';
NOT : 'NOT';

SUBTOTAL: 'subTotal';
ROWS_AFTER: 'rowsAfter';
FILTER: 'filter';
LOOKUP_DATA: 'lookupData';
PICK_FIRST: 'pickFirst';
LOOK_BACK: 'lookBack';
DEFAULT_VALUE: 'defaultValue';
INT: 'int';
STR: 'string';
DEC: 'decimal';

// Whitespace and comments
WS:                 [ \t\r\n\u000C]+ -> skip;
LINE_COMMENT:       '//' ~[\r\n]*    -> channel(HIDDEN);
COMMENT:            '/*' .*? '*/'    -> channel(HIDDEN);

STRING
    : '\'' ( ~('\''|'\\') | ('\\' .) )* '\''
    | '"' ( ~('"'|'\\') | ('\\' .) )* '"'
    | 'R\'' (~'\'')* '\''
    | 'R"'(~'"')* '"'
    ;

NUMBER: [0-9][0-9]*;
IDENTIFIER: LetterOrDigit+;

fragment LetterOrDigit
    : Letter
    | [0-9]
    ;

fragment Letter
    : [a-zA-Z_]
    ;

