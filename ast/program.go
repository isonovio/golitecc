package ast

import (
	"bytes"
	"golite/token"
)

type Program struct {
	*token.Token
	decls []Declaration
}

func NewProgram(decls []Declaration, token *token.Token) *Program {
	return &Program{token, decls}
}
func (p *Program) String() string {
	var out bytes.Buffer
	for _, decl := range p.decls {
		out.WriteString(decl.String() + "\n\n")
	}
	return out.String()
}
