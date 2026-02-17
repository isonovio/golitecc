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
	*token.Token
	val int
}

func NewIntLit(tok *token.Token, val int) *IntLit {
	return &IntLit{tok, val}
}
func (i *IntLit) String() string {
	return strconv.Itoa(i.val)
}
func (i *IntLit) GetToken() *token.Token {
	return i.Token
}
func (*IntLit) isExpression() {}
func (*IntLit) GetType() internal.Type {
	return internal.INT
}
func (*IntLit) isLiteral() {}

// ------------ BoolLit ------------

type BoolLit struct {
	*token.Token
	val bool
}

func NewBoolLit(tok *token.Token, val bool) *BoolLit {
	return &BoolLit{tok, val}
}
func (b *BoolLit) String() string {
	return strconv.FormatBool(b.val)
}
func (b *BoolLit) GetToken() *token.Token {
	return b.Token
}
func (*BoolLit) isExpression() {}
func (*BoolLit) GetType() internal.Type {
	return internal.BOOL
}
func (*BoolLit) isLiteral() {}

// ------------ NilLit ------------

type NilLit struct {
	*token.Token
}

func NewNilLit(tok *token.Token) *NilLit {
	return &NilLit{tok}
}
func (n *NilLit) String() string {
	return "nil"
}
func (n *NilLit) GetToken() *token.Token {
	return n.Token
}
func (*NilLit) isExpression() {}
func (*NilLit) GetType() internal.Type {
	return internal.NIL
}
func (*NilLit) isLiteral() {}
