package ast

import (
	"bytes"
	"golite/token"
)

// ------------ StructDecl ------------

type TypeDecl struct {
	*token.Token
	Id     string
	Fields []*FieldDecl
}

func NewTypeDecl(tok *token.Token, id string, fields []*FieldDecl) *TypeDecl {
	return &TypeDecl{
		Token:  tok,
		Id:     id,
		Fields: fields,
	}
}
func (s *TypeDecl) String() string {
	var out bytes.Buffer
	out.WriteString("type " + s.Id + " struct {\n")
	for _, decl := range s.Fields {
		out.WriteString(decl.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}
func (s *TypeDecl) GetToken() *token.Token {
	return s.Token
}
func (s *TypeDecl) isDeclaration() {}

// ------------ VarDecl ------------

type VarDecl struct {
	*token.Token
	Ids []string
	Ty  Type
}

func NewVarDecl(tok *token.Token, ids []string, ty Type) *VarDecl {
	return &VarDecl{
		Token: tok,
		Ids:   ids,
		Ty:    ty,
	}
}
func (v *VarDecl) String() string {
	var out bytes.Buffer
	out.WriteString("var ")
	for i, id := range v.Ids {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(id)
	}
	out.WriteString(" " + v.Ty.String() + ";")
	return out.String()
}
func (v *VarDecl) GetToken() *token.Token {
	return v.Token
}
func (v *VarDecl) isDeclaration() {}

// ------------ FuncDecl ------------

type FuncDecl struct {
	*token.Token
	Id       string
	Params   []*FieldDecl
	RetType  Type
	VarDecls []*VarDecl
	Stmts    []Statement
}

func NewFuncDecl(tok *token.Token, id string, params []*FieldDecl, retType Type, vardecls []*VarDecl, stmts []Statement) *FuncDecl {
	return &FuncDecl{
		Token:    tok,
		Id:       id,
		Params:   params,
		RetType:  retType,
		VarDecls: vardecls,
		Stmts:    stmts,
	}
}
func (f *FuncDecl) String() string {
	var out bytes.Buffer
	out.WriteString("func " + f.Id + "(")
	for i, decl := range f.Params {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(decl.String())
	}
	if f.RetType != nil {
		out.WriteString(") " + f.RetType.String() + " {\n")
	} else {
		out.WriteString(") {\n")
	}
	for _, decl := range f.VarDecls {
		out.WriteString(decl.String() + "\n")
	}
	for _, stmt := range f.Stmts {
		out.WriteString(stmt.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}
func (f *FuncDecl) GetToken() *token.Token {
	return f.Token
}
func (f *FuncDecl) isDeclaration() {}
