parser grammar GoliteParser;

options {
	tokenVocab = GoliteLexer;
}

program: typedecl* vardecl* funcdecl* EOF;

typedecl:
	TYPE ID STRUCT LBRACE (fielddecl SEMICOLON)+ RBRACE SEMICOLON;
vardecl: VAR ID (COMMA ID)* type SEMICOLON;
funcdecl:
	FUNC ID LPAREN (fielddecl (COMMA fielddecl)*)? RPAREN (type)? LBRACE vardecl* stmt* RBRACE;

stmt:
	assignstmt
	| printstmt
	| readstmt
	| deletestmt
	| condstmt
	| loopstmt
	| returnstmt
	| invocstmt;
block: LBRACE stmt* RBRACE;
assignstmt: lvalue EQUALS expr SEMICOLON;
printstmt: PRINTF LPAREN STR (COMMA expr)* RPAREN SEMICOLON;
readstmt: SCAN lvalue SEMICOLON;
deletestmt: DELETE expr SEMICOLON;
condstmt: IF LPAREN expr RPAREN block (ELSE block)?;
loopstmt: FOR LPAREN expr RPAREN block;
returnstmt: RETURN expr? SEMICOLON;
invocstmt: invocexpr SEMICOLON;

expr: andterm (OROR andterm)*;
andterm: eqterm (ANDAND eqterm)*;
eqterm: relterm ((EQEQ | EXCLEQ) relterm)*;
relterm: addterm ((GT | GTEQ | LT | LTEQ) addterm)*;
addterm: multterm ((PLUS | MINUS) multterm)*;
multterm: unaryterm ((ASTERISK | FSLASH) unaryterm)*;
unaryterm: (EXCL | MINUS)? selectorterm;
selectorterm: factor (DOT ID)*;

factor:
	LPAREN expr RPAREN
	| ID
	| invocexpr
	| NUM
	| NEW ID
	| TRUE
	| FALSE
	| NIL;
invocexpr: ID LPAREN (expr (COMMA expr)*)? RPAREN;

type: INT | BOOL | ASTERISK ID;
fielddecl: ID type;
lvalue: ID (DOT ID)*;
