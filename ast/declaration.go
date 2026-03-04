package ast

import (
	"golite/token"
	"strings"
)

// ------------ StructDecl ------------

type TypeDef struct {
	tok *token.Token

	id     string
	fields []*FieldDecl
}

func (t *TypeDef) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewTypeDef(tok *token.Token, id string, fields []*FieldDecl) *TypeDef {
	return &TypeDef{
		tok:    tok,
		id:     id,
		fields: fields,
	}
}
func (s *TypeDef) String() string {
	var out strings.Builder
	out.WriteString("type " + s.id + " struct {\n")
	for _, decl := range s.fields {
		out.WriteString(decl.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}
func (s *TypeDef) GetToken() *token.Token {
	return s.tok
}
func (s *TypeDef) isDeclaration() {}

// ------------ VarDecl ------------

type VarDecl struct {
	tok *token.Token

	ids []string
	ty  Type
}

func (v *VarDecl) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewVarDecl(tok *token.Token, ids []string, ty Type) *VarDecl {
	return &VarDecl{
		tok: tok,
		ids: ids,
		ty:  ty,
	}
}
func (v *VarDecl) String() string {
	var out strings.Builder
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
func (v *VarDecl) GetToken() *token.Token {
	return v.tok
}
func (v *VarDecl) isDeclaration() {}

// ------------ FuncDecl ------------

type FuncDef struct {
	tok *token.Token

	id       string
	args     []*FieldDecl
	retTy    Type
	varDecls []*VarDecl
	stmts    []Statement
}

func (n *FuncDef) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewFuncDef(tok *token.Token, id string, args []*FieldDecl, retType Type, vardecls []*VarDecl, stmts []Statement) *FuncDef {
	return &FuncDef{
		tok:      tok,
		id:       id,
		args:     args,
		retTy:    retType,
		varDecls: vardecls,
		stmts:    stmts,
	}
}
func (n *FuncDef) String() string {
	var out strings.Builder
	out.WriteString("func " + n.id + "(")
	for i, decl := range n.args {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(decl.String())
	}
	if n.retTy != nil {
		out.WriteString(") " + n.retTy.String() + " {\n")
	} else {
		out.WriteString(") {\n")
	}
	for _, decl := range n.varDecls {
		out.WriteString(decl.String() + "\n")
	}
	for _, stmt := range n.stmts {
		out.WriteString(stmt.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}
func (n *FuncDef) GetToken() *token.Token {
	return n.tok
}
func (n *FuncDef) isDeclaration() {}
