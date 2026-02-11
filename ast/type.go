package ast

import "golite/token"

type Type interface {
	Node
	isType()
}

// ------------ Types ------------

type IntType struct {
	*token.Token
}

func NewIntType(tok *token.Token) *IntType {
	return &IntType{tok}
}
func (i *IntType) isType() {}
func (i *IntType) String() string {
	return "int"
}

type BoolType struct {
	*token.Token
}

func NewBoolType(tok *token.Token) *BoolType {
	return &BoolType{tok}
}
func (b *BoolType) isType() {}

func (b *BoolType) String() string {
	return "bool"
}

type StructPtrType struct {
	*token.Token
	id string
}

func NewStructPtrType(tok *token.Token, id string) *StructPtrType {
	return &StructPtrType{tok, id}
}
func (s *StructPtrType) isType() {}
func (s *StructPtrType) String() string {
	return "*" + s.id
}

// ------------ TypeDecl ------------

type FieldDecl struct {
	*token.Token
	Id string
	Ty Type
}

func NewFieldDecl(tok *token.Token, id string, ty Type) *FieldDecl {
	return &FieldDecl{tok, id, ty}
}
func (t *FieldDecl) String() string {
	return t.Id + " " + t.Ty.String()
}
