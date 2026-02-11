package ast

import (
	"bytes"
	"golite/token"
)

type Program struct {
	*token.Token
	Typedecls []*TypeDecl
	Vardecls  []*VarDecl
	Funcdecls []*FuncDecl
}

func NewProgram(tok *token.Token, typedecls []*TypeDecl, vardecls []*VarDecl, funcdecls []*FuncDecl) *Program {
	return &Program{tok, typedecls, vardecls, funcdecls}
}
func (p *Program) String() string {
	var out bytes.Buffer

	out.WriteString("Type Declaration: \n")
	for _, decl := range p.Typedecls {
		out.WriteString(decl.String() + "\n\n")
	}
	out.WriteString("Variable Declaration: \n")
	for _, decl := range p.Vardecls {
		out.WriteString(decl.String() + "\n\n")
	}
	out.WriteString("Function Declaration: \n")
	for _, decl := range p.Funcdecls {
		out.WriteString(decl.String() + "\n\n")
	}
	return out.String()
}
