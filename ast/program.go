package ast

import (
	"bytes"
	"golite/token"
)

type Program struct {
	*token.Token
	TypeDecls []*TypeDecl
	VarDecls  []*VarDecl
	FuncDecls []*FuncDecl
}

func NewProgram(tok *token.Token, typedecls []*TypeDecl, vardecls []*VarDecl, funcdecls []*FuncDecl) *Program {
	return &Program{tok, typedecls, vardecls, funcdecls}
}
func (p *Program) String() string {
	var out bytes.Buffer

	out.WriteString("// Type Definition: \n")
	for _, decl := range p.TypeDecls {
		out.WriteString(decl.String() + "\n\n")
	}
	out.WriteString("// Variable Declarations: \n")
	for _, decl := range p.VarDecls {
		out.WriteString(decl.String() + "\n\n")
	}
	out.WriteString("// Function Definitions: \n")
	for _, decl := range p.FuncDecls {
		out.WriteString(decl.String() + "\n\n")
	}
	return out.String()
}
func (p *Program) GetToken() *token.Token {
	return p.Token
}
