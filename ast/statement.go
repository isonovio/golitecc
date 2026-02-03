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
	lval LValue
	rval Expression
}

func NewAssignStmt(tok *token.Token, lval LValue, rval Expression) *AssignStmt {
	return &AssignStmt{tok, lval, rval}
}
func (*AssignStmt) isStatement() {}
func (a *AssignStmt) String() string {
	return a.lval.String() + " = " + a.rval.String() + ";"
}

// ------------ PrintStmt ------------
type PrintStmt struct {
	tok    *token.Token
	fmtStr string
	exprs  []Expression
}

func NewPrintStmt(tok *token.Token, fmtStr string, exprs []Expression) *PrintStmt {
	return &PrintStmt{tok, fmtStr, exprs}
}
func (*PrintStmt) isStatement() {}
func (p *PrintStmt) String() string {
	var out bytes.Buffer
	out.WriteString("printf(\"" + p.fmtStr + "\"")
	for _, expr := range p.exprs {
		out.WriteString(", " + expr.String())
	}
	out.WriteString(");")
	return out.String()
}

// ------------ ReadStmt ------------
type ReadStmt struct {
	*token.Token
	lval LValue
}

func NewReadStmt(tok *token.Token, lval LValue) *ReadStmt {
	return &ReadStmt{tok, lval}
}
func (*ReadStmt) isStatement() {}
func (r *ReadStmt) String() string {
	return "scan " + r.lval.String() + ";"
}

// ------------ DeleteStmt ------------
type DeleteStmt struct {
	*token.Token
	expr Expression
}

func NewDeleteStmt(tok *token.Token, expr Expression) *DeleteStmt {
	return &DeleteStmt{tok, expr}
}
func (*DeleteStmt) isStatement() {}
func (d *DeleteStmt) String() string {
	return "delete " + d.expr.String()
}

// ------------ CondStmt ------------
type CondStmt struct {
	tok        *token.Token
	cond       Expression
	trueBlock  []Statement
	falseBlock []Statement
}

func NewCondStmt(tok *token.Token, cond Expression, trueBlock, falseBlock []Statement) *CondStmt {
	return &CondStmt{tok, cond, trueBlock, falseBlock}
}
func (*CondStmt) isStatement() {}
func (c *CondStmt) String() string {
	var out bytes.Buffer
	out.WriteString("if (" + c.cond.String() + ") {\n")
	for _, stmt := range c.trueBlock {
		out.WriteString(stmt.String() + "\n")
	}
	if len(c.falseBlock) > 0 {
		out.WriteString("} else {\n")
		for _, stmt := range c.falseBlock {
			out.WriteString(stmt.String() + "\n")
		}
	}
	out.WriteString("}")
	return out.String()
}

// ------------ LoopStmt ------------
type LoopStmt struct {
	tok   *token.Token
	cond  Expression
	block []Statement
}

func NewLoopStmt(tok *token.Token, cond Expression, block []Statement) *LoopStmt {
	return &LoopStmt{tok, cond, block}
}
func (*LoopStmt) isStatement() {}
func (l *LoopStmt) String() string {
	var out bytes.Buffer
	out.WriteString("for (" + l.cond.String() + ") {\n")
	for _, stmt := range l.block {
		out.WriteString(stmt.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}

// ------------ ReturnStmt ------------
type ReturnStmt struct {
	*token.Token
	expr Expression
}

func NewReturnStmt(tok *token.Token, expr Expression) *ReturnStmt {
	return &ReturnStmt{tok, expr}
}
func (*ReturnStmt) isStatement() {}
func (r *ReturnStmt) String() string {
	if r.expr == nil {
		return "return;"
	}
	return "return " + r.expr.String() + ";"
}

// ------------ InvocStmt ------------
type InvocStmt struct {
	*token.Token
	expr *InvocExpr
}

func NewInvocStmt(tok *token.Token, expr *InvocExpr) *InvocStmt {
	return &InvocStmt{tok, expr}
}
func (*InvocStmt) isStatement() {}
func (i *InvocStmt) String() string {
	return i.expr.String() + ";"
}
