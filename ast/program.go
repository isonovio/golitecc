package ast

import (
	"golite/token"
	"strings"
)

type Program struct {
	tok *token.Token

	typeDefs []*TypeDef
	varDecls []*VarDecl
	funcDefs []*FuncDef
}

func (n *Program) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewProgram(tok *token.Token, typeDefs []*TypeDef, varDecls []*VarDecl, funcDefs []*FuncDef) *Program {
	return &Program{tok: tok, typeDefs: typeDefs, varDecls: varDecls, funcDefs: funcDefs}
}
func (n *Program) String() string {
	var out strings.Builder

	out.WriteString("// Type Definitions: \n")
	for _, decl := range n.typeDefs {
		out.WriteString(decl.String() + "\n\n")
	}
	out.WriteString("// Variable Declarations: \n")
	for _, decl := range n.varDecls {
		out.WriteString(decl.String() + "\n\n")
	}
	out.WriteString("// Function Definitions: \n")
	for _, decl := range n.funcDefs {
		out.WriteString(decl.String() + "\n\n")
	}
	return out.String()
}
func (n *Program) GetToken() *token.Token {
	return n.tok
}
