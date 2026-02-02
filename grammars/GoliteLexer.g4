// based on specs at https://lsamuels.github.io/mpcs51300-site/assignments/proj_overview/index.html

lexer grammar GoliteLexer;

// keywords

TYPE: 'type';
INT: 'int';
BOOL: 'bool';
STRUCT: 'struct';
VAR: 'var';
FUNC: 'func';
TRUE: 'true';
FALSE: 'false';
NIL: 'nil';

RETURN: 'return';
NEW: 'new';
DELETE: 'delete';
SCAN: 'scan';
PRINTF: 'printf';

IF: 'if';
ELSE: 'else';
FOR: 'for';


// symbols
LBRACE: '{';
RBRACE: '}';
LPAREN: '(';
RPAREN: ')';
LBRACK: '[';
RBRACK: ']';
SEMICOLON: ';';
COMMA: ',';
DOT: '.';

EQUALS: '=';
BOOL_NOT: '!';
BOOL_AND: '&&';
BOOL_OR: '||';
CMP_EQ: '==';
CMP_NEQ: '!=';
CMP_LT: '<';
CMP_LE: '<=';
CMP_GT: '>';
CMP_GE: '>=';
PLUS: '+';
MINUS: '-';
FSLASH: '/';
ASTERISK: '*';

// types
ID: [a-zA-Z][a-zA-Z0-9]*;
NUM: '0' | [1-9][0-9]*;
STR: '"' ( '\\' . | ~["\\])* '"';

COMMENT: '//' (~[\r\n])* -> skip;
WS: [ \r\t\n]+ -> skip;
