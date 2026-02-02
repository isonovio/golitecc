package ast

import (
	"bytes"
	"golite/token"
)

type Expression interface {
	Node
	isExpression()
}

type LValue interface {
	Expression
	isLValue()
}

// ------------ InvocExpr ------------

type InvocExpr struct {
	*token.Token
	fn   string
	args []Expression
}

func NewInvocExpr(tok *token.Token, fn string, args []Expression) *InvocExpr {
	return &InvocExpr{tok, fn, args}
}
func (*InvocExpr) isExpression() {}
func (i *InvocExpr) String() string {
	var out bytes.Buffer
	out.WriteString(i.fn + "(")
	for idx, arg := range i.args {
		if idx > 0 {
			out.WriteString(", ")
		}
		out.WriteString(arg.String())
	}
	out.WriteString(")")
	return out.String()
}

// ------------ FieldAccessExpr ------------

type FieldAccessExpr struct {
	*token.Token
	expr  Expression
	field string
}

func NewFieldAccessExpr(tok *token.Token, expr Expression, field string) *FieldAccessExpr {
	return &FieldAccessExpr{tok, expr, field}
}
func (*FieldAccessExpr) isExpression() {}
func (*FieldAccessExpr) isLValue()     {}
func (f *FieldAccessExpr) String() string {
	return f.expr.String() + "." + f.field

}

// ------------ NewExpr ------------

type NewExpr struct {
	*token.Token
	ty Type
}

func NewNewExpr(tok *token.Token, ty Type) *NewExpr {
	return &NewExpr{tok, ty}
}
func (*NewExpr) isExpression() {}
func (n *NewExpr) String() string {
	return "new " + n.ty.String()
}

// ------------ VarExpr ------------

type VarExpr struct {
	*token.Token
	id string
}

func NewVarExpr(tok *token.Token, id string) *VarExpr {
	return &VarExpr{tok, id}
}
func (*VarExpr) isExpression() {}
func (*VarExpr) isLValue()     {}
func (v *VarExpr) String() string {
	return v.id
}

// ------------ BinaryExpr ------------

type BinaryExpr struct {
	*token.Token
	op    BinOp
	left  Expression
	right Expression
}

func NewBinaryExpr(tok *token.Token, Expression, op BinOp, left, right Expression) *BinaryExpr {
	return &BinaryExpr{tok, op, left, right}
}
func (*BinaryExpr) isExpression() {}
func (b *BinaryExpr) String() string {
	return b.left.String() + " " + BinOpString(b.op) + " " + b.right.String()
}

// ------------ UnaryExpr ------------

type UnaryExpr struct {
	*token.Token
	op   UnOp
	expr Expression
}

func NewUnaryExpr(tok *token.Token, op UnOp, expr Expression) *UnaryExpr {
	return &UnaryExpr{tok, op, expr}
}
func (*UnaryExpr) isExpression() {}
func (u *UnaryExpr) String() string {
	return UnOpString(u.op) + u.expr.String()
}
