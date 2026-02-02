lexer grammar GoliteLexer;

// keywords
TYPE: 'type';
STRUCT: 'struct';
INT: 'int';
BOOL: 'bool';
VAR: 'var';
FUNC: 'func';
RETURN: 'return';
NEW: 'new';
DELETE: 'delete';
SCAN: 'scan';
PRINTF: 'printf';
IF: 'if';
ELSE: 'else';
FOR: 'for';
TRUE: 'true';
FALSE: 'false';
NIL: 'nil';

// punctuations
LBRACE: '{';
RBRACE: '}';
LPAREN: '(';
RPAREN: ')';
LBRACK: '[';
RBRACK: ']';
SEMICOLON: ';';
ASTERISK: '*';
COMMA: ',';
DOT: '.';
EQUALS: '=';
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

// patterns
ID: [a-zA-Z][a-zA-Z0-9]*;
NUM: '0' | [1-9][0-9]*;
STR: '"' ( '\\' . | ~["\\])* '"';

// ignored
COMMENT: '//' (~[\r\n])* -> skip;
WS: [ \r\t\n]+ -> skip;
