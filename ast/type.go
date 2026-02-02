package ast

import "golite/token"

type Type interface {
	Node
	isType()
}

// ------------ Types ------------

type IntType struct {
}

func (i *IntType) isType() {}

func (i *IntType) String() string {
	return "int"
}

type BoolType struct {
}

func (b *BoolType) isType() {}

func (b *BoolType) String() string {
	return "bool"
}

type StructPtrType struct {
	id string
}

func (s *StructPtrType) isType() {}

func (s *StructPtrType) String() string {
	return "*" + s.id
}

// does not exist in the language
type voidType struct{}

func (v *voidType) isType() {}

// ------------ TypeDecl ------------

type TypeDecl struct {
	*token.Token
	id string
	ty Type
}

func (t *TypeDecl) String() string {
	return t.id + " " + t.ty.String()
}
