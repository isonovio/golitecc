parser grammar GoliteParser;

options {
    tokenVocab = GoliteLexer;
}

program: typeDecl* varDecl* funcDecl* EOF;

typeDecl:
    TYPE ID STRUCT LBRACE (fieldDecl SEMICOLON)+ RBRACE SEMICOLON;
varDecl: VAR ID (COMMA ID)* type SEMICOLON;
funcDecl:
    FUNC ID LPAREN (fieldDecl (COMMA fieldDecl)*)? RPAREN (type)? LBRACE varDecl* stmt* RBRACE;

stmt:
    assignStmt
    | printStmt
    | readStmt
    | deleteStmt
    | condStmt
    | loopStmt
    | returnStmt
    | invocStmt;
block: LBRACE stmt* RBRACE;
assignStmt: lvalue EQUALS expr SEMICOLON;
printStmt: PRINTF LPAREN STR (COMMA expr)* RPAREN SEMICOLON;
readStmt: SCAN lvalue SEMICOLON;
deleteStmt: DELETE expr SEMICOLON;
condStmt: IF LPAREN expr RPAREN block (ELSE block)?;
loopStmt: FOR LPAREN expr RPAREN block;
returnStmt: RETURN expr? SEMICOLON;
invocStmt: invocExpr SEMICOLON;

expr: andTerm (OROR andTerm)*;
andTerm: eqTerm (ANDAND eqTerm)*;
eqTerm: relTerm (eqOp relTerm)*;
eqOp: EQEQ | EXCLEQ;
relTerm: addTerm (relOp addTerm)*;
relOp: GT | GTEQ | LT | LTEQ;
addTerm: multTerm (addOp multTerm)*;
addOp: PLUS | MINUS;
multTerm: unaryTerm (multOp unaryTerm)*;
multOp: ASTERISK | FSLASH;
unaryTerm: (EXCL | MINUS)? selectorTerm;
selectorTerm: factor (DOT ID)*;

factor:
    LPAREN expr RPAREN
    | ID
    | invocExpr
    | NUM
    | newptrExpr
    | TRUE
    | FALSE
    | NIL;
invocExpr: ID LPAREN (expr (COMMA expr)*)? RPAREN;
newptrExpr: NEW ID;

type: INT | BOOL | ASTERISK ID;
fieldDecl: ID type;
lvalue: ID (DOT ID)*;
