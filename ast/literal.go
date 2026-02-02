package ast

import (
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

func (*IntLit) isExpression() {}
func (*IntLit) isLiteral()    {}
func (i *IntLit) String() string {
	return strconv.Itoa(i.val)
}
func NewIntLit(tok *token.Token, val int) *IntLit {
	return &IntLit{tok, val}
}

// ------------ BoolLit ------------
type BoolLit struct {
	*token.Token
	val bool
}

func (*BoolLit) isExpression() {}
func (*BoolLit) isLiteral()    {}
func (b *BoolLit) String() string {
	return strconv.FormatBool(b.val)
}
func NewBoolLit(tok *token.Token, val bool) *BoolLit {
	return &BoolLit{tok, val}
}

// ------------ NilLit ------------
type NilLit struct {
	*token.Token
}

func (*NilLit) isExpression() {}
func (*NilLit) isLiteral()    {}
func (n *NilLit) String() string {
	return "nil"
}
func NewNilLit(tok *token.Token) *NilLit {
	return &NilLit{tok}
}
