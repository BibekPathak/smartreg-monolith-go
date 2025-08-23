parser grammar ValidationExpressionParser;

options { tokenVocab=ValidationLexer; }

validationExpression
    : booleanExpression EOF
    ;

booleanExpression
    : comparisonExpression                                                      #comparisonBooleanExpression
    | functionCall                                                              #functionCallBooleanExpression
    | LPAREN booleanExpression RPAREN                                           #parenBooleanExpression
    | left=booleanExpression logicalOperator right=booleanExpression            #logicalExpression
    ;

comparisonExpression
    : left=arithmeticExpression comparisonOperator right=arithmeticExpression
    ;

arithmeticExpression
    : valueExpression                                                           #variableExpression
    | LPAREN arithmeticExpression RPAREN                                        #parenArithmeticExpression
    | left=arithmeticExpression operator=DIVIDE right=arithmeticExpression      #divArithmeticExpression
    | left=arithmeticExpression operator=MULTIPLY right=arithmeticExpression    #mulArithmeticExpression
    | left=arithmeticExpression operator=PLUS right=arithmeticExpression        #addArithmeticExpression
    | left=arithmeticExpression operator=MINUS right=arithmeticExpression       #subArithmeticExpression
    ;

comparisonOperator
    : EQ | NEQ | LT | LTE | GT | GTE
    ;

valueExpression
    : variableNameExpression
    | literalExpression
    ;

literalExpression
    : NUMBER
    | STRING
    ;

variableNameExpression
    : AT_AT reportName=IDENTIFIER DOT varName=IDENTIFIER
    ;

logicalOperator
    : AND
    | OR
    ;

functionCall
    : CHECK_TYPE LPAREN variableNameExpression COMMA dataType RPAREN              #checkTypeFunctionCall
    | THRESHOLD LPAREN arithmeticExpression COMMA arithmeticExpression RPAREN     #thresholdFunctionCall
    ;

dataType
    : STRING_TYPE
    | INTEGER_TYPE
    | BOOLEAN_TYPE
    | DATE_TYPE
    | DOUBLE_TYPE
    | LONG_TYPE
    ;
