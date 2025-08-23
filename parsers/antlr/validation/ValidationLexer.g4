lexer grammar ValidationLexer;

options { caseInsensitive = true; }


// ==== PUNCTUATION ====
LPAREN : '(' ;
RPAREN : ')' ;
COMMA  : ',' ;
DOT: '.';

// Arithmetic operators
PLUS  : '+' ;   // Addition
MINUS : '-' ;   // Subtraction
MULTIPLY   : '*' ;   // Multiplication
DIVIDE   : '/' ;   // Division

// Comparison operators (relational)
EQ    : '=' ;   // Equal
NEQ   : '!=' ;  // Not equal to
GT    : '>' ;   // Greater than
LT    : '<' ;   // Less than
GTE   : '>=' ;  // Greater than or equal to
LTE   : '<=' ;  // Less than or equal to
EQUAL_TO: '==';

// Spark data types
STRING_TYPE  : 'STRING' ;
INTEGER_TYPE : 'INTEGER' ;
BOOLEAN_TYPE : 'BOOLEAN' ;
DATE_TYPE    : 'DATE' ;
DOUBLE_TYPE  : 'DOUBLE' ;
LONG_TYPE    : 'LONG' ;

// Functions
CHECK_TYPE : 'CHECK_TYPE' ;
THRESHOLD  : 'THRESHOLD' ;

//logical
AND: 'AND';
OR: 'OR';

AT_AT: '@@';

fragment LETTER : [A-Z] ;

fragment DIGIT
    : [0-9]
    ;

fragment DECIMAL_DIGITS
    : DIGIT+ '.' DIGIT*
    | '.' DIGIT+
    | DIGIT+
    ;

IDENTIFIER
    : LETTER (LETTER | DIGIT | '_')*
    ;

NUMBER
    : DECIMAL_DIGITS
    ;

STRING
    : '\'' ( ~('\''|'\\') | ('\\' .) )* '\''
    | '"' ( ~('"'|'\\') | ('\\' .) )* '"'
    ;

// Whitespace and comments
WS:                 [ \t\r\n\u000C]+ -> skip;
LINE_COMMENT:       '//' ~[\r\n]*    -> channel(HIDDEN);
COMMENT:            '/*' .*? '*/'    -> channel(HIDDEN);

