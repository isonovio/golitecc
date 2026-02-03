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

// ------------ FieldExpr ------------

type FieldExpr struct {
	*token.Token
	expr  Expression
	field string
}

func NewFieldExpr(tok *token.Token, expr Expression, field string) *FieldExpr {
	return &FieldExpr{tok, expr, field}
}
func (*FieldExpr) isExpression() {}
func (*FieldExpr) isLValue()     {}
func (f *FieldExpr) String() string {
	return f.expr.String() + "." + f.field

}

// ------------ NewptrExpr ------------

type NewptrExpr struct {
	*token.Token
	ty string
}

func NewNewptrExpr(tok *token.Token, ty string) *NewptrExpr {
	return &NewptrExpr{tok, ty}
}
func (*NewptrExpr) isExpression() {}
func (n *NewptrExpr) String() string {
	return "(new " + n.ty + ")"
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
	op  BinOp
	lhs Expression
	rhs Expression
}

func NewBinaryExpr(tok *token.Token, op BinOp, lhs, rhs Expression) *BinaryExpr {
	return &BinaryExpr{tok, op, lhs, rhs}
}
func (*BinaryExpr) isExpression() {}
func (b *BinaryExpr) String() string {
	return "(" + b.lhs.String() + " " + BinOpString(b.op) + " " + b.rhs.String() + ")"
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
	return "(" + UnOpString(u.op) + u.expr.String() + ")"
}
