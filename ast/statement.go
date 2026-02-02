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
	tok  *token.Token
	lval LValue
	expr Expression
}

func NewAssignStmt(tok *token.Token, lval LValue, expr Expression) *AssignStmt {
	return &AssignStmt{tok, lval, expr}
}
func (*AssignStmt) isStatement() {}
func (a *AssignStmt) String() string {
	return a.lval.String() + " = " + a.expr.String() + ";"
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
	tok  *token.Token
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
	tok  *token.Token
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
		out.WriteString("\t" + stmt.String() + "\n")
	}
	if len(c.falseBlock) > 0 {
		out.WriteString("} else {\n")
		for _, stmt := range c.falseBlock {
			out.WriteString("\t" + stmt.String() + "\n")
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
		out.WriteString("\t" + stmt.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}

// ------------ ReturnStmt ------------
type ReturnStmt struct {
	tok  *token.Token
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

// ------------ ExprStmt ------------
type ExprStmt struct {
	tok  *token.Token
	expr Expression
}

func NewExprStmt(tok *token.Token, expr Expression) *ExprStmt {
	return &ExprStmt{tok, expr}
}
func (*ExprStmt) isStatement() {}
func (e *ExprStmt) String() string {
	return e.expr.String() + ";"
}
