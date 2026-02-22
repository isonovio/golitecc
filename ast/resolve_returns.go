package ast

import (
	"golite/context"
)

// ------------ Program ------------

type ReturnProvider interface {
	ResolveReturns(errors []*context.LocalError) []*context.LocalError
}

func (n *Program) ResolveReturns(errors []*context.LocalError) []*context.LocalError {
	for _, decl := range n.funcDefs {
		errors = decl.ResolveReturns(errors)
	}
	return errors
}

func (n *FuncDef) ResolveReturns(errors []*context.LocalError) []*context.LocalError {
	funcReturns := false
	for _, stmt := range n.stmts {
		if stmt.ResolveReturns() {
			funcReturns = true
			break
		}
	}

	if !funcReturns && n.retTy != nil {
		msg := "function needs a return value"
		errors = append(errors, context.NewLocalError(n.GetToken(), msg))
	}
	return errors
}

// ------------ Statements ------------

func (n *AssignStmt) ResolveReturns() bool {
	return false
}

func (n *PrintStmt) ResolveReturns() bool {
	return false
}

func (n *ReadStmt) ResolveReturns() bool {
	return false
}

func (n *DeleteStmt) ResolveReturns() bool {
	return false
}

func (n *CondStmt) ResolveReturns() bool {
	thenReturns := false
	for _, stmt := range n.brThen {
		if stmt.ResolveReturns() {
			thenReturns = true
			break
		}
	}
	elseReturns := false
	for _, stmt := range n.brElse {
		if stmt.ResolveReturns() {
			elseReturns = true
			break
		}
	}
	if thenReturns && elseReturns {
		return true
	}
	return false
}

func (n *LoopStmt) ResolveReturns() bool {
	return false
}

func (n *ReturnStmt) ResolveReturns() bool {
	return true
}

func (n *InvocStmt) ResolveReturns() bool {
	return false
}
