package ast

import (
	"bytes"
	"golite/token"
)

// ------------ StructDecl ------------

type TypeDecl struct {
	*token.Token
	id     string
	fields []*FieldDecl
}

func NewTypeDecl(tok *token.Token, id string, fields []*FieldDecl) *TypeDecl {
	return &TypeDecl{
		Token:  tok,
		id:     id,
		fields: fields,
	}
}
func (s *TypeDecl) isDeclaration() {}
func (s *TypeDecl) String() string {
	var out bytes.Buffer
	out.WriteString("type " + s.id + " struct {\n")
	for _, decl := range s.fields {
		out.WriteString(decl.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}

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
func (v *VarDecl) isDeclaration() {}
func (v *VarDecl) String() string {
	var out bytes.Buffer
	out.WriteString("var ")
	for i, id := range v.ids {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(id)
	}
	out.WriteString(" " + v.ty.String() + ";")
	return out.String()
}

// ------------ FuncDecl ------------

type FuncDecl struct {
	*token.Token
	id       string
	params   []*FieldDecl
	retType  Type
	vardecls []*VarDecl
	stmts    []Statement
}

func NewFuncDecl(tok *token.Token, id string, params []*FieldDecl, retType Type, vardecls []*VarDecl, stmts []Statement) *FuncDecl {
	return &FuncDecl{
		Token:    tok,
		id:       id,
		params:   params,
		retType:  retType,
		vardecls: vardecls,
		stmts:    stmts,
	}
}
func (f *FuncDecl) isDeclaration() {}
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
	} else {
		out.WriteString(") {\n")
	}
	for _, decl := range f.vardecls {
		out.WriteString(decl.String() + "\n")
	}
	for _, stmt := range f.stmts {
		out.WriteString(stmt.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}
