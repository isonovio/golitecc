package ast

import (
	"bytes"
	"golite/internal"
	"golite/llvm"
	"golite/st"
	"golite/token"
)

type Expression interface {
	Node
	isExpression()
	GetType() internal.Type

	// return the accessor to access the result of the expression with
	ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor
}

type LValue interface {
	Expression
	isLValue()

	ResolveLVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor
}

// ------------ InvocExpr ------------

type InvocExpr struct {
	*token.Token
	Fn   string
	Args []Expression
	Type internal.Type
}

func NewInvocExpr(tok *token.Token, fn string, args []Expression) *InvocExpr {
	return &InvocExpr{tok, fn, args, nil}
}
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
func (i *InvocExpr) GetToken() *token.Token {
	return i.Token
}
func (*InvocExpr) isExpression() {}
func (i *InvocExpr) GetType() internal.Type {
	return i.Type
}

// ------------ FieldExpr ------------

type FieldExpr struct {
	*token.Token
	Expr  Expression
	Field string
	Type  internal.Type
}

func NewFieldExpr(tok *token.Token, expr Expression, field string) *FieldExpr {
	return &FieldExpr{tok, expr, field, nil}
}
func (f *FieldExpr) String() string {
	return f.Expr.String() + "." + f.Field
}
func (f *FieldExpr) GetToken() *token.Token {
	return f.Token
}
func (*FieldExpr) isExpression() {}
func (f *FieldExpr) GetType() internal.Type {
	return f.Type
}
func (*FieldExpr) isLValue() {}

// ------------ NewptrExpr ------------

type NewptrExpr struct {
	*token.Token
	Ty   string
	Type internal.Type
}

func NewNewptrExpr(tok *token.Token, ty string) *NewptrExpr {
	return &NewptrExpr{tok, ty, nil}
}
func (n *NewptrExpr) String() string {
	return "(new " + n.Ty + ")"
}
func (n *NewptrExpr) GetToken() *token.Token {
	return n.Token
}
func (*NewptrExpr) isExpression() {}
func (n *NewptrExpr) GetType() internal.Type {
	return n.Type
}

// ------------ VarExpr ------------

type VarExpr struct {
	*token.Token
	Id   string
	Type internal.Type
}

func NewVarExpr(tok *token.Token, id string) *VarExpr {
	return &VarExpr{tok, id, nil}
}
func (v *VarExpr) String() string {
	return v.Id
}
func (v *VarExpr) GetToken() *token.Token {
	return v.Token
}
func (*VarExpr) isExpression() {}
func (v *VarExpr) GetType() internal.Type {
	return v.Type
}
func (*VarExpr) isLValue() {}

// ------------ BinaryExpr ------------

type BinaryExpr struct {
	*token.Token
	op   internal.BinOp
	Lhs  Expression
	Rhs  Expression
	Type internal.Type
}

func NewBinaryExpr(tok *token.Token, op internal.BinOp, lhs, rhs Expression) *BinaryExpr {
	return &BinaryExpr{tok, op, lhs, rhs, nil}
}
func (b *BinaryExpr) String() string {
	return "(" + b.Lhs.String() + " " + internal.BinOpString(b.op) + " " + b.Rhs.String() + ")"
}
func (b *BinaryExpr) GetToken() *token.Token {
	return b.Token
}
func (*BinaryExpr) isExpression() {}
func (b *BinaryExpr) GetType() internal.Type {
	return b.Type
}
func (b *BinaryExpr) GetBinOp() internal.BinOp {
	return b.op
}

// ------------ UnaryExpr ------------

type UnaryExpr struct {
	*token.Token
	op   internal.UnOp
	Expr Expression
	Type internal.Type
}

func NewUnaryExpr(tok *token.Token, op internal.UnOp, expr Expression) *UnaryExpr {
	return &UnaryExpr{tok, op, expr, nil}
}
func (u *UnaryExpr) String() string {
	return "(" + internal.UnOpString(u.op) + u.Expr.String() + ")"
}
func (u *UnaryExpr) GetToken() *token.Token {
	return u.Token
}
func (*UnaryExpr) isExpression() {}
func (u *UnaryExpr) GetType() internal.Type {
	return u.Type
}
func (u *UnaryExpr) GetUnOp() internal.UnOp {
	return u.op
}
