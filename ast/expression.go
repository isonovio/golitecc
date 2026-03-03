package ast

import (
	"golite/context"
	"golite/internal"
	"golite/llvm"
	"golite/st"
	"golite/token"
	"strings"
)

type Expression interface {
	Node
	isExpression()
	GetType() internal.Type

	NameProvider
	// retTy allows inference for nil
	// if retTy == nil, after calling, need to check expr.GetType() is not nil
	ResolveTypes(st st.SymbolTable, retTy internal.Type) *context.LocalError
	ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value
}

type LValue interface {
	Expression
	isLValue()

	ResolveLVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value
}

// ------------ InvocExpr ------------

type InvocExpr struct {
	tok *token.Token
	ty  internal.Type

	fn   string
	args []Expression
}

func (n *InvocExpr) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewInvocExpr(tok *token.Token, fn string, args []Expression) *InvocExpr {
	return &InvocExpr{tok: tok, ty: nil, fn: fn, args: args}
}
func (n *InvocExpr) String() string {
	var out strings.Builder
	out.WriteString(n.fn + "(")
	for idx, arg := range n.args {
		if idx > 0 {
			out.WriteString(", ")
		}
		out.WriteString(arg.String())
	}
	out.WriteString(")")
	return out.String()
}
func (n *InvocExpr) GetToken() *token.Token {
	return n.tok
}
func (*InvocExpr) isExpression() {}
func (n *InvocExpr) GetType() internal.Type {
	return n.ty
}

// ------------ FieldExpr ------------

type FieldExpr struct {
	tok *token.Token
	ty  internal.Type

	expr  Expression
	field string
}

func (n *FieldExpr) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewFieldExpr(tok *token.Token, expr Expression, field string) *FieldExpr {
	return &FieldExpr{tok: tok, ty: nil, expr: expr, field: field}
}
func (n *FieldExpr) String() string {
	return n.expr.String() + "." + n.field
}
func (n *FieldExpr) GetToken() *token.Token {
	return n.tok
}
func (*FieldExpr) isExpression() {}
func (n *FieldExpr) GetType() internal.Type {
	return n.ty
}
func (*FieldExpr) isLValue() {}

// ------------ NewptrExpr ------------

type NewptrExpr struct {
	tok *token.Token
	ty  internal.Type

	id string
}

func (n *NewptrExpr) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewNewptrExpr(tok *token.Token, id string) *NewptrExpr {
	return &NewptrExpr{tok: tok, ty: nil, id: id}
}
func (n *NewptrExpr) String() string {
	return "(new " + n.id + ")"
}
func (n *NewptrExpr) GetToken() *token.Token {
	return n.tok
}
func (*NewptrExpr) isExpression() {}
func (n *NewptrExpr) GetType() internal.Type {
	return n.ty
}

// ------------ VarExpr ------------

type VarExpr struct {
	tok *token.Token
	ty  internal.Type

	id string
}

func (n *VarExpr) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewVarExpr(tok *token.Token, id string) *VarExpr {
	return &VarExpr{tok: tok, ty: nil, id: id}
}
func (n *VarExpr) String() string {
	return n.id
}
func (n *VarExpr) GetToken() *token.Token {
	return n.tok
}
func (*VarExpr) isExpression() {}
func (n *VarExpr) GetType() internal.Type {
	return n.ty
}
func (*VarExpr) isLValue() {}

// ------------ BinaryExpr ------------

type BinaryExpr struct {
	tok  *token.Token
	ty   internal.Type
	opTy internal.Type

	op  internal.BinOp
	lhs Expression
	rhs Expression
}

func (n *BinaryExpr) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewBinaryExpr(tok *token.Token, op internal.BinOp, lhs, rhs Expression) *BinaryExpr {
	return &BinaryExpr{tok: tok, ty: nil, opTy: nil, op: op, lhs: lhs, rhs: rhs}
}
func (n *BinaryExpr) String() string {
	return "(" + n.lhs.String() + " " + internal.BinOpString(n.op) + " " + n.rhs.String() + ")"
}
func (n *BinaryExpr) GetToken() *token.Token {
	return n.tok
}
func (*BinaryExpr) isExpression() {}
func (n *BinaryExpr) GetType() internal.Type {
	return n.ty
}
func (n *BinaryExpr) GetBinOp() internal.BinOp {
	return n.op
}

// ------------ UnaryExpr ------------

type UnaryExpr struct {
	tok *token.Token
	ty  internal.Type

	op   internal.UnOp
	expr Expression
}

func (n *UnaryExpr) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewUnaryExpr(tok *token.Token, op internal.UnOp, expr Expression) *UnaryExpr {
	return &UnaryExpr{tok: tok, ty: nil, op: op, expr: expr}
}
func (n *UnaryExpr) String() string {
	return "(" + internal.UnOpString(n.op) + n.expr.String() + ")"
}
func (n *UnaryExpr) GetToken() *token.Token {
	return n.tok
}
func (*UnaryExpr) isExpression() {}
func (n *UnaryExpr) GetType() internal.Type {
	return n.ty
}
func (n *UnaryExpr) GetUnOp() internal.UnOp {
	return n.op
}
