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
	Fn   string
	Args []Expression
}

func NewInvocExpr(tok *token.Token, fn string, args []Expression) *InvocExpr {
	return &InvocExpr{tok, fn, args}
}
func (*InvocExpr) isExpression() {}

func (i *InvocExpr) String() string {
	var out bytes.Buffer
	out.WriteString(i.Fn + "(")
	for idx, arg := range i.Args {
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
	Expr  Expression
	Field string
}

func NewFieldExpr(tok *token.Token, expr Expression, field string) *FieldExpr {
	return &FieldExpr{tok, expr, field}
}
func (*FieldExpr) isExpression() {}
func (*FieldExpr) isLValue()     {}
func (f *FieldExpr) String() string {
	return f.Expr.String() + "." + f.Field

}

// ------------ NewptrExpr ------------

type NewptrExpr struct {
	*token.Token
	Ty string
}

func NewNewptrExpr(tok *token.Token, ty string) *NewptrExpr {
	return &NewptrExpr{tok, ty}
}
func (*NewptrExpr) isExpression() {}
func (n *NewptrExpr) String() string {
	return "(new " + n.Ty + ")"
}

// ------------ VarExpr ------------

type VarExpr struct {
	*token.Token
	Id string
}

func NewVarExpr(tok *token.Token, id string) *VarExpr {
	return &VarExpr{tok, id}
}
func (*VarExpr) isExpression() {}
func (*VarExpr) isLValue()     {}
func (v *VarExpr) String() string {
	return v.Id
}

// ------------ BinaryExpr ------------

type BinaryExpr struct {
	*token.Token
	op  BinOp
	Lhs Expression
	Rhs Expression
}

func NewBinaryExpr(tok *token.Token, op BinOp, lhs, rhs Expression) *BinaryExpr {
	return &BinaryExpr{tok, op, lhs, rhs}
}
func (*BinaryExpr) isExpression() {}
func (b *BinaryExpr) String() string {
	return "(" + b.Lhs.String() + " " + BinOpString(b.op) + " " + b.Rhs.String() + ")"
}

// ------------ UnaryExpr ------------

type UnaryExpr struct {
	*token.Token
	op   UnOp
	Expr Expression
}

func NewUnaryExpr(tok *token.Token, op UnOp, expr Expression) *UnaryExpr {
	return &UnaryExpr{tok, op, expr}
}
func (*UnaryExpr) isExpression() {}
func (u *UnaryExpr) String() string {
	return "(" + UnOpString(u.op) + u.Expr.String() + ")"
}
