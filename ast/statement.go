package ast

import (
	"bytes"
	"golite/token"
)

type Statement interface {
	Node
	isStatement()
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
func (*AssignStmt) isStatement() {}
func (a *AssignStmt) String() string {
	return a.Lval.String() + " = " + a.Rval.String() + ";"
}

// ------------ PrintStmt ------------
type PrintStmt struct {
	tok    *token.Token
	fmtStr string
	Exprs  []Expression
}

func NewPrintStmt(tok *token.Token, fmtStr string, exprs []Expression) *PrintStmt {
	return &PrintStmt{tok, fmtStr, exprs}
}
func (*PrintStmt) isStatement() {}
func (p *PrintStmt) String() string {
	var out bytes.Buffer
	out.WriteString("printf(\"" + p.fmtStr + "\"")
	for _, expr := range p.Exprs {
		out.WriteString(", " + expr.String())
	}
	out.WriteString(");")
	return out.String()
}

// ------------ ReadStmt ------------
type ReadStmt struct {
	*token.Token
	Lval LValue
}

func NewReadStmt(tok *token.Token, lval LValue) *ReadStmt {
	return &ReadStmt{tok, lval}
}
func (*ReadStmt) isStatement() {}
func (r *ReadStmt) String() string {
	return "scan " + r.Lval.String() + ";"
}

// ------------ DeleteStmt ------------
type DeleteStmt struct {
	*token.Token
	Expr Expression
}

func NewDeleteStmt(tok *token.Token, expr Expression) *DeleteStmt {
	return &DeleteStmt{tok, expr}
}
func (*DeleteStmt) isStatement() {}
func (d *DeleteStmt) String() string {
	return "delete " + d.Expr.String()
}

// ------------ CondStmt ------------
type CondStmt struct {
	tok        *token.Token
	Cond       Expression
	TrueBlock  []Statement
	FalseBlock []Statement
}

func NewCondStmt(tok *token.Token, cond Expression, trueBlock, falseBlock []Statement) *CondStmt {
	return &CondStmt{tok, cond, trueBlock, falseBlock}
}
func (*CondStmt) isStatement() {}
func (c *CondStmt) String() string {
	var out bytes.Buffer
	out.WriteString("if (" + c.Cond.String() + ") {\n")
	for _, stmt := range c.TrueBlock {
		out.WriteString(stmt.String() + "\n")
	}
	if len(c.FalseBlock) > 0 {
		out.WriteString("} else {\n")
		for _, stmt := range c.FalseBlock {
			out.WriteString(stmt.String() + "\n")
		}
	}
	out.WriteString("}")
	return out.String()
}

// ------------ LoopStmt ------------
type LoopStmt struct {
	tok   *token.Token
	Cond  Expression
	Block []Statement
}

func NewLoopStmt(tok *token.Token, cond Expression, block []Statement) *LoopStmt {
	return &LoopStmt{tok, cond, block}
}
func (*LoopStmt) isStatement() {}
func (l *LoopStmt) String() string {
	var out bytes.Buffer
	out.WriteString("for (" + l.Cond.String() + ") {\n")
	for _, stmt := range l.Block {
		out.WriteString(stmt.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}

// ------------ ReturnStmt ------------
type ReturnStmt struct {
	*token.Token
	Expr Expression
}

func NewReturnStmt(tok *token.Token, expr Expression) *ReturnStmt {
	return &ReturnStmt{tok, expr}
}
func (*ReturnStmt) isStatement() {}
func (r *ReturnStmt) String() string {
	if r.Expr == nil {
		return "return;"
	}
	return "return " + r.Expr.String() + ";"
}

// ------------ InvocStmt ------------
type InvocStmt struct {
	*token.Token
	Expr *InvocExpr
}

func NewInvocStmt(tok *token.Token, expr *InvocExpr) *InvocStmt {
	return &InvocStmt{tok, expr}
}
func (*InvocStmt) isStatement() {}
func (i *InvocStmt) String() string {
	return i.Expr.String() + ";"
}
