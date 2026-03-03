package ast

import (
	"golite/internal"
	"golite/token"
	"strconv"
)

type Literal interface {
	Expression
	isLiteral()
}

// ------------ IntLit ------------

type IntLit struct {
	tok *token.Token

	val int
}

func (i *IntLit) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewIntLit(tok *token.Token, val int) *IntLit {
	return &IntLit{tok: tok, val: val}
}
func (i *IntLit) String() string {
	return strconv.Itoa(i.val)
}
func (i *IntLit) GetToken() *token.Token {
	return i.tok
}
func (*IntLit) isExpression() {}
func (*IntLit) GetType() internal.Type {
	return internal.INT
}
func (*IntLit) isLiteral() {}

// ------------ BoolLit ------------

type BoolLit struct {
	tok *token.Token

	val bool
}

func (b *BoolLit) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewBoolLit(tok *token.Token, val bool) *BoolLit {
	return &BoolLit{tok: tok, val: val}
}
func (b *BoolLit) String() string {
	return strconv.FormatBool(b.val)
}
func (b *BoolLit) GetToken() *token.Token {
	return b.tok
}
func (*BoolLit) isExpression() {}
func (*BoolLit) GetType() internal.Type {
	return internal.BOOL
}
func (*BoolLit) isLiteral() {}

// ------------ NilLit ------------

type NilLit struct {
	tok *token.Token
	ty  internal.Type
}

func (n *NilLit) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewNilLit(tok *token.Token) *NilLit {
	return &NilLit{tok: tok, ty: nil}
}
func (n *NilLit) String() string {
	return "nil"
}
func (n *NilLit) GetToken() *token.Token {
	return n.tok
}
func (*NilLit) isExpression() {}
func (n *NilLit) GetType() internal.Type {
	return n.ty
}
func (*NilLit) isLiteral() {}
