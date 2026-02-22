package ast

import (
	"golite/context"
	"golite/internal"
	"golite/st"
	"golite/token"
)

type Type interface {
	Node
	isType()

	// semantic analysis
	ResolveNames(st st.SymbolTable) (internal.Type, *context.LocalError)
}

// ------------ Types ------------

type IntType struct {
	tok *token.Token
}

func NewIntType(tok *token.Token) *IntType {
	return &IntType{tok}
}
func (i *IntType) String() string {
	return "int"
}
func (i *IntType) GetToken() *token.Token {
	return i.tok
}
func (i *IntType) isType() {}

type BoolType struct {
	tok *token.Token
}

func NewBoolType(tok *token.Token) *BoolType {
	return &BoolType{tok}
}
func (b *BoolType) String() string {
	return "bool"
}
func (b *BoolType) GetToken() *token.Token {
	return b.tok
}
func (b *BoolType) isType() {}

type StructPtrType struct {
	tok *token.Token

	id string
}

func NewStructPtrType(tok *token.Token, id string) *StructPtrType {
	return &StructPtrType{tok, id}
}
func (s *StructPtrType) String() string {
	return "*" + s.id
}
func (s *StructPtrType) GetToken() *token.Token {
	return s.tok
}
func (s *StructPtrType) isType() {}

// ------------ TypeDecl ------------

type FieldDecl struct {
	tok *token.Token

	id string
	ty Type
}

func NewFieldDecl(tok *token.Token, id string, ty Type) *FieldDecl {
	return &FieldDecl{tok, id, ty}
}
func (n *FieldDecl) String() string {
	return n.id + " " + n.ty.String()
}
func (n *FieldDecl) GetToken() *token.Token {
	return n.tok
}
