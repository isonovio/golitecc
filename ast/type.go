package ast

import (
	"golite/internal"
	"golite/llvm"
	"golite/token"
)

type Type interface {
	Node
	isType()
	GetType() internal.Type
	ResolveLLVM(p *llvm.Program) llvm.Type
}

// ------------ Types ------------

type IntType struct {
	*token.Token
}

func NewIntType(tok *token.Token) *IntType {
	return &IntType{tok}
}
func (i *IntType) String() string {
	return "int"
}
func (i *IntType) GetToken() *token.Token {
	return i.Token
}
func (i *IntType) isType() {}
func (i *IntType) GetType() internal.Type {
	return internal.INT
}
func (i *IntType) ResolveLLVM(p *llvm.Program) llvm.Type {
	return llvm.I64
}

type BoolType struct {
	*token.Token
}

func NewBoolType(tok *token.Token) *BoolType {
	return &BoolType{tok}
}
func (b *BoolType) String() string {
	return "bool"
}
func (b *BoolType) GetToken() *token.Token {
	return b.Token
}
func (b *BoolType) isType() {}
func (b *BoolType) GetType() internal.Type {
	return internal.BOOL
}
func (n *BoolType) ResolveLLVM(p *llvm.Program) llvm.Type {
	return llvm.I1
}

type StructPtrType struct {
	*token.Token
	id string
}

func NewStructPtrType(tok *token.Token, id string) *StructPtrType {
	return &StructPtrType{tok, id}
}
func (s *StructPtrType) String() string {
	return "*" + s.id
}
func (s *StructPtrType) GetToken() *token.Token {
	return s.Token
}
func (s *StructPtrType) isType() {}
func (s *StructPtrType) GetType() internal.Type {
	return internal.GetStructPtrType(s.id)
}
func (n *StructPtrType) ResolveLLVM(p *llvm.Program) llvm.Type {
	return llvm.NewPtrType(p.GetStructType(n.id))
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
func (n *FieldDecl) String() string {
	return n.Id + " " + n.Ty.String()
}
func (n *FieldDecl) GetToken() *token.Token {
	return n.Token
}
