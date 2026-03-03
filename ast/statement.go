package ast

import (
	"golite/context"
	"golite/internal"
	"golite/llvm"
	"golite/st"
	"golite/token"
	"strings"
)

type Statement interface {
	Node
	isStatement()

	NameProvider
	ResolveTypes(st st.SymbolTable, retTy internal.Type, errors []*context.LocalError) []*context.LocalError
	// resolves whether a statement returns with the correct return type on all paths
	// returns whether the statement shortcuts the scope
	ResolveReturns() bool
	// return the block to be used by the next instruction
	// return whether the block returns; if returns, the block is nil
	ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) (*llvm.Block, bool)
}

// ------------ AssignStmt ------------
type AssignStmt struct {
	tok *token.Token

	lval LValue
	rval Expression
}

func (n *AssignStmt) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewAssignStmt(tok *token.Token, lval LValue, rval Expression) *AssignStmt {
	return &AssignStmt{tok: tok, lval: lval, rval: rval}
}
func (n *AssignStmt) String() string {
	return n.lval.String() + " = " + n.rval.String() + ";"
}
func (n *AssignStmt) GetToken() *token.Token {
	return n.tok
}
func (*AssignStmt) isStatement() {}

// ------------ PrintStmt ------------
type PrintStmt struct {
	tok *token.Token

	fmtStr string
	exprs  []Expression
}

func (n *PrintStmt) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewPrintStmt(tok *token.Token, fmtStr string, exprs []Expression) *PrintStmt {
	return &PrintStmt{tok: tok, fmtStr: fmtStr, exprs: exprs}
}
func (n *PrintStmt) String() string {
	var out strings.Builder
	out.WriteString("printf(\"" + n.fmtStr + "\"")
	for _, expr := range n.exprs {
		out.WriteString(", " + expr.String())
	}
	out.WriteString(");")
	return out.String()
}
func (n *PrintStmt) GetToken() *token.Token {
	return n.tok
}
func (*PrintStmt) isStatement() {}
func (n *PrintStmt) GetFmtStr() string {
	return n.fmtStr
}

// ------------ ReadStmt ------------
type ReadStmt struct {
	tok *token.Token

	lval LValue
}

func (r *ReadStmt) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewReadStmt(tok *token.Token, lval LValue) *ReadStmt {
	return &ReadStmt{tok: tok, lval: lval}
}
func (r *ReadStmt) String() string {
	return "scan " + r.lval.String() + ";"
}
func (r *ReadStmt) GetToken() *token.Token {
	return r.tok
}
func (*ReadStmt) isStatement() {}

// ------------ DeleteStmt ------------
type DeleteStmt struct {
	tok *token.Token

	expr Expression
}

func (n *DeleteStmt) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewDeleteStmt(tok *token.Token, expr Expression) *DeleteStmt {
	return &DeleteStmt{tok: tok, expr: expr}
}
func (n *DeleteStmt) GetToken() *token.Token {
	return n.tok
}
func (n *DeleteStmt) String() string {
	return "delete " + n.expr.String()
}
func (*DeleteStmt) isStatement() {}

// ------------ CondStmt ------------
type CondStmt struct {
	tok *token.Token

	cond   Expression
	brThen []Statement
	brElse []Statement
}

func (n *CondStmt) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewCondStmt(tok *token.Token, cond Expression, brThen, brElse []Statement) *CondStmt {
	return &CondStmt{tok: tok, cond: cond, brThen: brThen, brElse: brElse}
}
func (n *CondStmt) String() string {
	var out strings.Builder
	out.WriteString("if (" + n.cond.String() + ") {\n")
	for _, stmt := range n.brThen {
		out.WriteString(stmt.String() + "\n")
	}
	if len(n.brElse) > 0 {
		out.WriteString("} else {\n")
		for _, stmt := range n.brElse {
			out.WriteString(stmt.String() + "\n")
		}
	}
	out.WriteString("}")
	return out.String()
}
func (n *CondStmt) GetToken() *token.Token {
	return n.tok
}
func (n *CondStmt) isStatement() {}

// ------------ LoopStmt ------------
type LoopStmt struct {
	tok *token.Token

	cond Expression
	body []Statement
}

func (n *LoopStmt) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewLoopStmt(tok *token.Token, cond Expression, body []Statement) *LoopStmt {
	return &LoopStmt{tok: tok, cond: cond, body: body}
}
func (n *LoopStmt) String() string {
	var out strings.Builder
	out.WriteString("for (" + n.cond.String() + ") {\n")
	for _, stmt := range n.body {
		out.WriteString(stmt.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}
func (n *LoopStmt) GetToken() *token.Token {
	return n.tok
}
func (n *LoopStmt) isStatement() {}

// ------------ ReturnStmt ------------
type ReturnStmt struct {
	tok *token.Token

	expr Expression
}

func (n *ReturnStmt) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewReturnStmt(tok *token.Token, expr Expression) *ReturnStmt {
	return &ReturnStmt{tok: tok, expr: expr}
}
func (n *ReturnStmt) String() string {
	if n.expr == nil {
		return "return;"
	}
	return "return " + n.expr.String() + ";"
}
func (n *ReturnStmt) GetToken() *token.Token {
	return n.tok
}
func (n *ReturnStmt) isStatement() {}

// ------------ InvocStmt ------------
type InvocStmt struct {
	tok  *token.Token
	expr *InvocExpr
}

func (i *InvocStmt) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewInvocStmt(tok *token.Token, expr *InvocExpr) *InvocStmt {
	return &InvocStmt{tok: tok, expr: expr}
}
func (i *InvocStmt) String() string {
	return i.expr.String() + ";"
}
func (i *InvocStmt) GetToken() *token.Token {
	return i.tok
}
func (i *InvocStmt) isStatement() {}
