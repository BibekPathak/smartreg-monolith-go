lexer grammar VariableLexer;

options { caseInsensitive = true; }

CONCAT: '||';
IF: 'if';
ELSE: 'else';
AND: 'and';
OR: 'or';
NOT_L: '!';
QUESTION : '?';
AT_AT: '@@';
AT_HASH: '#@';
AT_QUARTER: 'Q@';
AT_YEAR: 'Y@';
HASH_QUARTER: 'Q#';
HASH_YEAR: 'Y#';
DOLLAR: '$$';
HASH: '##';
LPAREN: '{';
RPAREN: '}';
DOT: '.';
EQUAL: '=';
EQUAL_TO: '==';
NOT_EQUAL: '!=';
GT: '>';
GTE: '>=';
LT: '<';
LTE: '<=';
COMMA: ',';
QUOTE: '\'';
SEMICOLON: ';';
IN: 'in';
NOT: 'not';

LBRACKET: '(';
RBRACKET: ')';
PLUS: '+';
MINUS: '-';
MULTIPLY: '*';
DIVIDE: '/';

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

DECIMAL_VALUE
    : DECIMAL_DIGITS
    ;
NUMBER: [0-9][0-9]*;
IDENTIFIER: LetterOrDigit+;

fragment LetterOrDigit
    : Letter
    | Digit
    ;

fragment DECIMAL_DIGITS
    : Digit+ '.' Digit*
    | '.' Digit+
    ;

fragment Digit
    : [0-9]
    ;

fragment Letter
    : [a-z_]
    ;
