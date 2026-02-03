package ast

import (
	"bytes"
	"golite/token"
)

type Declaration interface {
	isDeclaration()
	String() string
}

// ------------ StructDecl ------------

type StructDecl struct {
	*token.Token
	id     string
	fields []TypeDecl
}

func NewStructDecl(tok *token.Token, id string, fields []TypeDecl) *StructDecl {
	return &StructDecl{
		Token:  tok,
		id:     id,
		fields: fields,
	}
}

func (s *StructDecl) String() string {
	var out bytes.Buffer
	out.WriteString("type " + s.id + " struct {\n")
	for _, decl := range s.fields {
		out.WriteString("\t" + decl.String() + "\n")
	}
	out.WriteString("}\n")
	return out.String()
}

func (s *StructDecl) isDeclaration() {}

// ------------ VarDecl ------------

type VarDecl struct {
	*token.Token
	ids []string
	ty  Type
}

func NewVarDecl(tok *token.Token, ids []string, ty Type) *VarDecl {
	return &VarDecl{
		Token: tok,
		ids:   ids,
		ty:    ty,
	}
}

func (v *VarDecl) String() string {
	var out bytes.Buffer
	out.WriteString("var ")
	for i, id := range v.ids {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(id)
	}
	out.WriteString(" " + v.ty.String() + "\n")
	return out.String()
}

func (v *VarDecl) isDeclaration() {}

// but not allowed inside control flow blocks
func (v *VarDecl) isStatement() {}

// ------------ FuncDecl ------------

type FuncDecl struct {
	*token.Token
	id      string
	params  []TypeDecl
	retType Type
	stmts   []Statement
}

func NewFuncDecl(tok *token.Token, id string, params []TypeDecl, retType Type, stmts []Statement) *FuncDecl {
	return &FuncDecl{
		Token:   tok,
		id:      id,
		params:  params,
		retType: retType,
		stmts:   stmts,
	}
}

func (f *FuncDecl) String() string {
	var out bytes.Buffer
	out.WriteString("func " + f.id + "(")
	for i, decl := range f.params {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(decl.String())
	}
	if f.retType != nil {
		out.WriteString(") " + f.retType.String() + " {\n")
	}
	for _, stmt := range f.stmts {
		out.WriteString("\t" + stmt.String() + "\n")
	}
	out.WriteString("}\n")
	return out.String()
}

func (f *FuncDecl) isDeclaration() {}
