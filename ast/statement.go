package ast

import (
	"bytes"
	"golite/context"
	"golite/internal"
	"golite/llvm"
	"golite/st"
	"golite/token"
)

type Statement interface {
	Node
	isStatement()

	// resolves whether a statement returns with the correct return type on all paths
	// returns whether the statement shortcuts the scope
	ResolveReturns(returnType internal.Type, errors []*context.LocalError) (bool, []*context.LocalError)

	// return the block to be used by the next instruction
	ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block
}

// ------------ AssignStmt ------------
type AssignStmt struct {
	*token.Token
	Lval LValue
	Rval Expression
}

func NewAssignStmt(tok *token.Token, lval LValue, rval Expression) *AssignStmt {
	return &AssignStmt{tok, lval, rval}
}
func (a *AssignStmt) String() string {
	return a.Lval.String() + " = " + a.Rval.String() + ";"
}
func (a *AssignStmt) GetToken() *token.Token {
	return a.Token
}
func (*AssignStmt) isStatement() {}

// ------------ PrintStmt ------------
type PrintStmt struct {
	*token.Token
	fmtStr string
	Exprs  []Expression
}

func NewPrintStmt(tok *token.Token, fmtStr string, exprs []Expression) *PrintStmt {
	return &PrintStmt{tok, fmtStr, exprs}
}
func (p *PrintStmt) String() string {
	var out bytes.Buffer
	out.WriteString("printf(\"" + p.fmtStr + "\"")
	for _, expr := range p.Exprs {
		out.WriteString(", " + expr.String())
	}
	out.WriteString(");")
	return out.String()
}
func (n *PrintStmt) GetToken() *token.Token {
	return n.Token
}
func (*PrintStmt) isStatement() {}
func (n *PrintStmt) GetFmtStr() string {
	return n.fmtStr
}

// ------------ ReadStmt ------------
type ReadStmt struct {
	*token.Token
	Lval LValue
}

func NewReadStmt(tok *token.Token, lval LValue) *ReadStmt {
	return &ReadStmt{tok, lval}
}
func (r *ReadStmt) String() string {
	return "scan " + r.Lval.String() + ";"
}
func (r *ReadStmt) GetToken() *token.Token {
	return r.Token
}
func (*ReadStmt) isStatement() {}

// ------------ DeleteStmt ------------
type DeleteStmt struct {
	*token.Token
	Expr Expression
}

func NewDeleteStmt(tok *token.Token, expr Expression) *DeleteStmt {
	return &DeleteStmt{tok, expr}
}
func (d *DeleteStmt) GetToken() *token.Token {
	return d.Token
}
func (d *DeleteStmt) String() string {
	return "delete " + d.Expr.String()
}
func (*DeleteStmt) isStatement() {}

// ------------ CondStmt ------------
type CondStmt struct {
	*token.Token
	Cond Expression
	Then []Statement
	Else []Statement
}

func NewCondStmt(tok *token.Token, cond Expression, trueBlock, falseBlock []Statement) *CondStmt {
	return &CondStmt{tok, cond, trueBlock, falseBlock}
}
func (c *CondStmt) String() string {
	var out bytes.Buffer
	out.WriteString("if (" + c.Cond.String() + ") {\n")
	for _, stmt := range c.Then {
		out.WriteString(stmt.String() + "\n")
	}
	if len(c.Else) > 0 {
		out.WriteString("} else {\n")
		for _, stmt := range c.Else {
			out.WriteString(stmt.String() + "\n")
		}
	}
	out.WriteString("}")
	return out.String()
}
func (c *CondStmt) GetToken() *token.Token {
	return c.Token
}
func (c *CondStmt) isStatement() {}

// ------------ LoopStmt ------------
type LoopStmt struct {
	*token.Token
	Cond Expression
	Body []Statement
}

func NewLoopStmt(tok *token.Token, cond Expression, block []Statement) *LoopStmt {
	return &LoopStmt{tok, cond, block}
}
func (l *LoopStmt) String() string {
	var out bytes.Buffer
	out.WriteString("for (" + l.Cond.String() + ") {\n")
	for _, stmt := range l.Body {
		out.WriteString(stmt.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}
func (l *LoopStmt) GetToken() *token.Token {
	return l.Token
}
func (l *LoopStmt) isStatement() {}

// ------------ ReturnStmt ------------
type ReturnStmt struct {
	*token.Token
	Expr Expression
}

func NewReturnStmt(tok *token.Token, expr Expression) *ReturnStmt {
	return &ReturnStmt{tok, expr}
}
func (r *ReturnStmt) String() string {
	if r.Expr == nil {
		return "return;"
	}
	return "return " + r.Expr.String() + ";"
}
func (r *ReturnStmt) GetToken() *token.Token {
	return r.Token
}
func (r *ReturnStmt) isStatement() {}

// ------------ InvocStmt ------------
type InvocStmt struct {
	*token.Token
	Expr *InvocExpr
}

func NewInvocStmt(tok *token.Token, expr *InvocExpr) *InvocStmt {
	return &InvocStmt{tok, expr}
}
func (i *InvocStmt) String() string {
	return i.Expr.String() + ";"
}
func (i *InvocStmt) GetToken() *token.Token {
	return i.Token
}
func (i *InvocStmt) isStatement() {}
