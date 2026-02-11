package ast

import (
	"bytes"
	"golite/token"
)

type Program struct {
	*token.Token
	typedecls []*TypeDecl
	vardecls  []*VarDecl
	funcdecls []*FuncDecl
}

func NewProgram(tok *token.Token, typedecls []*TypeDecl, vardecls []*VarDecl, funcdecls []*FuncDecl) *Program {
	return &Program{tok, typedecls, vardecls, funcdecls}
}
func (p *Program) String() string {
	var out bytes.Buffer

	out.WriteString("Type Declaration: \n")
	for _, decl := range p.typedecls {
		out.WriteString(decl.String() + "\n\n")
	}
	out.WriteString("Variable Declaration: \n")
	for _, decl := range p.vardecls {
		out.WriteString(decl.String() + "\n\n")
	}
	out.WriteString("Function Declaration: \n")
	for _, decl := range p.funcdecls {
		out.WriteString(decl.String() + "\n\n")
	}
	return out.String()
}
