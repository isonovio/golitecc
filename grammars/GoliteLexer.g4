lexer grammar GoliteLexer;

//  Also sourced https://lsamuels.github.io/mpcs51300-site/assignments/proj_overview/index.html

//  Keywords - Pulled from https://go.dev/ref/spec
//      We can remove if not needed later.

BREAK:          'break';
CASE:           'case';
//CHAN:           'chan';
CONST:          'const';
CONTINUE:       'continue';
DEFAULT:        'default';
//DEFER:          'defer';
DELETE:         'delete';
ELSE_IF:        'else if';
ELSE:           'else';
FALLTHROUGH:    'fallthrough';
FOR:            'for';
FUNC:           'func';
//GO:             'go';
//GOTO:           'goto';
ID:             'id';       //Effectivly 'this'
IF:             'if';
//IMPORT:         'import';
//INTERFACE:      'interface';
//MAP:            'map';
NEW:            'new';
NIL:            'nil';
NUMBER:         'number';
//PACKAGE:        'package';
PRINTF:         'printf';
RANGE:          'range';
RETURN:         'return';
SCAN:           'scan';
//SELECT:         'select';
STRUCT:         'struct';
SWITCH:         'switch';
TYPE:           'type';
VAR:            'var';

//  Operators and Punctuation
//      - Pulled from https://go.dev/ref/spec
PLUS:           '+';
MINUS:          '-';
MULTIPLY:       '*';
DIVIDE:         '/';
MODULUS:        '%';

BOOL_AND:       '&';
BOOL_OR:        '|';
BOOL_XOR:       '^';
L_SHIFT:        '<<';
R_SHIFT:        '>>';
BOOL_XAND:      '&^';

PLUS_ASSIGNMENT:        '+=';
MINUS_ASSIGNMENT:       '-=';
MULTIPLY_ASSIGNMENT:    '*=';
DIVIDE_ASSIGNMEMT:      '/=';
MODULUS_ASSIGNMENT:     '%=';

BOOL_AND_ASSIGNMENT:    '&=';
BOOL_OR_ASSIGNMENT:     '|=';
BOOL_XOR_ASSIGNMENT:    '^=';
L_SHIFT_ASSIGNMENT:     '<<=';
R_SHIFT_ASSIGNMENT:     '>>=';
BOOL_XAND_ASSIGNMENT:   '&^=';
SHORT_VAR_ASSIGNMENT:   ':=';

LOGICAL_AND:    '&&';
LOGICAL_OR:     '||';
CHANNEL_SEND:   '<-';
PLUS_PLUS:      '++';
MINUS_MINUS:    '--';

LOGICAL_EQUALS: '==';
LESS_THAN:      '<';
GREATER_THEN:   '>';
ASSIGNMENT:     '=';
LOGICAL_NOT:    '!';
BOOLEAN_NOT:    '~';

LOGICAL_NOT_EQUALS:     '!=';
LESS_THEN_EQUALS:       '<=';
GREATER_THEN_EQUALS:    '>=';

THREE_DOTS:             '...';
DOT:                    '.';
COMMA:                  ',';
COLON:                  ':';
SEMI_COLON:             ';';
L_PAREN:                '(';
R_PAREN:                ')';
L_SQUARE_BRACKET:       '[';
R_SQUARE_BRACKET:       ']';
L_CURLY_BRACE:          '{';
R_CURLY_BRACE:          '}';


//  Type Declerations
//      - Pulled (some) from https://go.dev/ref/spec
INT_LIT:                DECIMAL_LIT;
DECIMAL_LIT:            '0' | [1-9][0-8]*;

STRING_LIT:             RAW_STRING_LIT | INTERPERETED_STING_LIT;
RAW_STRING_LIT:         '\'' ( SIMPLE_CHAR ) '\'';
INTERPERETED_STING_LIT: '"' SIMPLE_CHAR* '"';
SIMPLE_CHAR:            [a-zA-Z0-9=+-_\\;:'",.<>/?`~\n];


BOOL_LIT:       'true' | 'false';

WHITE_SPACE:    [\t\n\r\f]+ -> skip;
