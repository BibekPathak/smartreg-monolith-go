parser grammar VariableParser;

options { tokenVocab=VariableLexer; }

reportVariableExpression
    : expression EOF
    ;

expression
    : valueExpression                                                                                #simpleExpression
    | (MINUS | PLUS) valueExpression                                                                 #unaryExpression
    | LBRACKET expression RBRACKET                                                                   #bracketExpression
    | left=expression operator=DIVIDE right=expression                                               #arithDivideExpression
    | left=expression operator=MULTIPLY right=expression                                             #arithMultiplyExpression
    | left=expression operator=PLUS right=expression                                                 #arithAddExpression
    | left=expression operator=MINUS right=expression                                                #arithSubExpression
    | conditionalExpression                                                                          #conditionalValueExpression
    | left=expression CONCAT right=expression                                                        #concatValueExpression
    | functionName=IDENTIFIER LBRACKET argument+=expression ( COMMA argument+=expression)* RBRACKET  #functionCallExpression
    ;

conditionalExpression
    : ifExpression (elseExpression)?
    ;

ifExpression
    : IF LBRACKET logicalCond=logicalExpression RBRACKET LPAREN output=expression RPAREN
    ;

elseExpression
    : ELSE conditionalExpression
    | ELSE LPAREN output=expression RPAREN
    ;    

logicalExpression
    : LBRACKET logicalExpression RBRACKET                                                              #logicalBracketExpression
    | NOT_L logicalExpression                                                                          #logicalNotExpression
    | left=logicalExpression AND right=logicalExpression                                               #logicalAndExpression
    | left=logicalExpression OR right=logicalExpression                                                #logicalOrExpression
    | left=expression logicalOp=(EQUAL_TO | NOT_EQUAL | GT | GTE | LT | LTE) right=expression          #logicalCompExpression
    ;

valueExpression
    : variableNameExpression
    | templateExpression
    | userInputExpression
    | literalExpression
    ;

literalExpression
    : DECIMAL_VALUE
    | NUMBER
    | STRING
    ;

variableNameExpression
    : (AT_AT | AT_HASH | AT_QUARTER | AT_YEAR) varName=IDENTIFIER
    | (AT_AT | AT_HASH | AT_QUARTER | AT_YEAR) reportName=IDENTIFIER DOT varName=IDENTIFIER
    ;

userInputExpression
    : QUESTION userInputName=IDENTIFIER QUESTION
    ;

//$$ - stands for current data object, ## - previous baseline data object, $# (to be used in drill down current first and then previous)
templateExpression
    : (HASH_QUARTER | HASH_YEAR | DOLLAR | HASH) dataObject DOT dataObjectColumn LPAREN templateCondition  RPAREN              //  $$do1.col1 { lookupData }
    | (HASH_QUARTER | HASH_YEAR | DOLLAR | HASH) dataObject DOT dataObjectColumn LPAREN pickFirst (SEMICOLON defaultValue)? RPAREN           //  $$do1.col1 { pickFirst }
    ;

templateCondition
    : lookupData  (SEMICOLON templateCondition)?    #lookupDataCondition
    | lookBack (SEMICOLON templateCondition)?       #lookBackCondition
    | defaultValue (SEMICOLON templateCondition)?   #defaultValueCondition
    ;

dataObject
    : IDENTIFIER
    ;

dataObjectColumn
    : IDENTIFIER
    ;

lookupData
    : LOOKUP_DATA filterList+=filterValues ( COMMA filterList+=filterValues )*
    ;

filterValues
    : filterCol (EQUAL|NOT_EQUAL) filterColValue
    | filterCol (NOT)? IN filterInColValue
    ;

filterCol
    : IDENTIFIER
    ;

filterColValue
    : STRING
    ;

filterInColValue
    : LBRACKET filterValueList += filterColListValue (COMMA filterValueList += filterColListValue)* RBRACKET
    ;

filterColListValue
    : STRING
    ;

lookBack
    : LOOK_BACK EQUAL lookupBackValue
    ;

lookupBackValue
    : NUMBER
    ;

pickFirst
    : PICK_FIRST
    ;

defaultValue
    : DEFAULT_VALUE value=STRING COMMA dataType=(INT|STR|DEC)
    ;
