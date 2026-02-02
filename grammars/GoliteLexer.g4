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
THIS:             'this';       //Effectivly 'this'
TYPE:           'type';
VAR:            'var';

//  Operators and Punctuation
//      - Pulled from https://go.dev/ref/spec


L_BRACE: '{';
R_BRACE: '}';
L_PAREN: '(';
R_PAREN: ')';
L_BRACK: '[';
R_BRACK: ']';

SEMICOLON: ';';
ASTERISK: '*';
COMMA: ',';
DOT: '.';

EQUALS: '=';
LOGICAL_NOT:    '!';
BOOL_AND: '&&';
BOOL_OR: '||';
CMP_EQ: '==';
CMP_NEQ: '!=';
CMP_LTE: '<';
CMP_LE: '<=';
CMP_GTE: '>';
CMP_GE: '>=';

PLUS: '+';
MINUS: '-';
FSLASH: '/';

PLUS_ASSIGNMENT:        '+=';
MINUS_ASSIGNMENT:       '-=';
MULTIPLY_ASSIGNMENT:    '*=';
DIVIDE_ASSIGNMEMT:      '/=';
MODULUS_ASSIGNMENT:     '%=';

//  Type Declerations
//      - Pulled (some) from https://go.dev/ref/spec


TYPE_STRING:    'string';
TYPE_BOOL:      'bool';
TYPE_INT:       'int';
TRUE:           'true';
FALSE:          'false';

ID: [a-zA-Z][a-zA-Z0-9]*;
NUMBER_LITERAL: '0' | [1-9][0-9]*;
STRING_LITERAL: '"' ( '\\' . | ~["\\])* '"';

COMMENT: '//' (~[\r\n])* -> skip;
WS: [ \r\t\n\f]+ -> skip;
