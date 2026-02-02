parser grammar GoliteParser;

options {
    tokenVocab='GoliteLexer';
}

program             : types declarations functions EOF;


type                : TYPE_INT | TYPE_BOOL | ASTERISK ID;
types               : type_declaration*;
type_declaration    : TYPE ID STRUCT L_BRACE fields R_BRACE SEMICOLON;

fields              : (field_declaration SEMICOLON)+;
field_declaration   : ID type;

declarations        : (declaration)*;
declaration         : VAR ids type SEMICOLON;

ids                 : ID (COMMA ID)*;

functions           : (function)*;
function            : FUNC ID parameters (type)? L_BRACE declarations statements R_BRACE;
parameters          : L_PAREN (field_declaration (COMMA field_declaration)*)? R_PAREN;

statements          : (statement)*;
statement           : assignment
                    | print
                    | read
                    | delete
                    | conditional
                    | loop
                    | return
                    | invocation;

block               : R_BRACE statements L_BRACE;

delete              : DELETE expression SEMICOLON;
read                : SCAN l_value SEMICOLON;
assignment          : l_value EQUALS expression SEMICOLON;
print               : PRINTF L_PAREN STRING_LITERAL (COMMA expression)* R_PAREN SEMICOLON;
conditional         : IF L_PAREN expression R_PAREN block (ELSE block)?;
loop                : FOR L_PAREN expression R_PAREN block;
return              : RETURN (expression)? SEMICOLON;
invocation          : ID arguments SEMICOLON;

arguments           : L_PAREN (expression (COMMA expression)*)? R_PAREN;
l_value             : ID (DOT ID)*;

expression          : expression (BOOL_OR term)+                                    #BoolOr
                    | expression (BOOL_AND term)+                                   #BoolAnd
                    | expression ((CMP_EQ || CMP_NEQ) term)+                        #Equal
                    | expression ((CMP_LE | CMP_GTE | CMP_LTE | CMP_GE) term)+      #Comaprisons
                    | expression ((PLUS | MINUS) term)+                             #AddSubtract
                    | expression ((ASTERISK | FSLASH) term)+                        #MiultiplyDivide
                    | (LOGICAL_NOT | MINUS)? term                                   #InvertNegate;
term                : factor (DOT ID)*                                              #Literal;

factor              : L_PAREN expression R_PAREN
                    | ID (arguments)?
                    | NUMBER_LITERAL
                    | NEW ID
                    | TRUE
                    | FALSE
                    | NIL;