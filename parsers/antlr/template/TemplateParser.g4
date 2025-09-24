parser grammar TemplateParser;

options { tokenVocab=TemplateLexer; }

//$$ - stands for current data object, ## - previous baseline data object, $# (to be used in drill down current first and then previous)
//Q# - previous quarter ending baseline, Y# - previous year ending baseline
templateExpression
    : variableNameExpression EOF
    | (HASH_QUARTER | HASH_YEAR | DOLLAR | HASH | DOLLAR_HASH) dataObject DOT dataObjectColumn LPAREN templateCondition  RPAREN EOF //  $$do1.col1 { subTotal rowAfter=2 ; filter col3=value3, col4=value4 }
    | (HASH_QUARTER | HASH_YEAR | DOLLAR | HASH) dataObject DOT dataObjectColumn LPAREN pickFirst ((SEMICOLON|TILDA_TILDA) defaultValue)? RPAREN EOF                       //  $$do1.col1 { pickFirst }
    | (DOLLAR | HASH | DOLLAR_HASH) dataObject DOT dataObjectColumn EOF     //  $$do1.col1
    ;

variableNameExpression
    : (AT_AT | HASH_AT | QUARTER_AT | YEAR_AT) varName=IDENTIFIER (LPAREN defaultValue RPAREN)?
    | (AT_AT | HASH_AT | QUARTER_AT | YEAR_AT) reportName=IDENTIFIER DOT varName=IDENTIFIER (LPAREN defaultValue RPAREN)?
    ;

templateCondition
    : subTotal ( (SEMICOLON|TILDA_TILDA) templateCondition)?       #subTotalCondition
    | lookupData  ((SEMICOLON|TILDA_TILDA) templateCondition)?    #lookupDataCondition
    | filter  ((SEMICOLON|TILDA_TILDA) templateCondition)?        #filterCondition
    | lookBack ((SEMICOLON|TILDA_TILDA) templateCondition)?       #lookBackCondition
    | defaultValue ((SEMICOLON|TILDA_TILDA) templateCondition)?   #defaultValueCondition
    ;

dataObject
    : IDENTIFIER
    ;

dataObjectColumn
    : IDENTIFIER
    ;

subTotal
    : SUBTOTAL ROWS_AFTER EQUAL rowsAfter
    ;

rowsAfter
    : NUMBER
    ;

filter
    : FILTER filterValues ( (COMMA|TILDA_EXCLAIMATION) filterValues )*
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
    : LBRACKET filterValueList += filterColListValue ((COMMA|TILDA_EXCLAIMATION) filterValueList += filterColListValue)* RBRACKET
    ;

filterColListValue
    : STRING
    ;

lookupData
    : LOOKUP_DATA filterValues ( (COMMA|TILDA_EXCLAIMATION) filterValues )*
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
    : DEFAULT_VALUE value=STRING (COMMA|TILDA_EXCLAIMATION) dataType=(INT|STR|DEC)
    ;







































