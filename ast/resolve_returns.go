package ast

import (
	"fmt"
	"golite/context"
	"golite/internal"
)

// ------------ Program ------------

type ReturnProvider interface {
	ResolveReturns(errors []*context.LocalError) []*context.LocalError
}

func (n *Program) ResolveReturns(errors []*context.LocalError) []*context.LocalError {
	for _, decl := range n.FuncDecls {
		errors = decl.ResolveReturns(errors)
	}
	return errors
}

func (n *FuncDecl) ResolveReturns(errors []*context.LocalError) []*context.LocalError {
	var returnType internal.Type
	if n.RetType == nil {
		returnType = internal.VOID
	} else {
		returnType = n.RetType.GetType()
	}

	for _, stmt := range n.Stmts {
		if stmtReturns, errors := stmt.ResolveReturns(returnType, errors); stmtReturns {
			return errors
		}
	}
	if returnType != internal.VOID {
		msg := "function needs a return value"
		errors = append(errors, context.NewLocalError(n.GetToken(), msg))
	}
	return errors
}

// ------------ Statements ------------

func (n *AssignStmt) ResolveReturns(returnType internal.Type, errors []*context.LocalError) (bool, []*context.LocalError) {
	return false, errors
}

func (n *PrintStmt) ResolveReturns(returnType internal.Type, errors []*context.LocalError) (bool, []*context.LocalError) {
	return false, errors
}

func (n *ReadStmt) ResolveReturns(returnType internal.Type, errors []*context.LocalError) (bool, []*context.LocalError) {
	return false, errors
}

func (n *DeleteStmt) ResolveReturns(returnType internal.Type, errors []*context.LocalError) (bool, []*context.LocalError) {
	return false, errors
}

func (n *CondStmt) ResolveReturns(returnType internal.Type, errors []*context.LocalError) (bool, []*context.LocalError) {
	thenReturns := false
	for _, stmt := range n.Then {
		var stmtReturns bool
		if stmtReturns, errors = stmt.ResolveReturns(returnType, errors); stmtReturns {
			thenReturns = true
		}
	}
	elseReturns := false
	for _, stmt := range n.Else {
		var stmtReturns bool
		if stmtReturns, errors = stmt.ResolveReturns(returnType, errors); stmtReturns {
			elseReturns = true
		}
	}
	if thenReturns && elseReturns {
		return true, errors
	}
	return false, errors
}

func (n *LoopStmt) ResolveReturns(returnType internal.Type, errors []*context.LocalError) (bool, []*context.LocalError) {
	for _, stmt := range n.Body {
		_, errors = stmt.ResolveReturns(returnType, errors)
	}
	return false, errors
}

func (n *ReturnStmt) ResolveReturns(returnType internal.Type, errors []*context.LocalError) (bool, []*context.LocalError) {
	if n.Expr == nil {
		if returnType != internal.VOID {
			msg := fmt.Sprintf("function expects return of type %s, return statement has no return value", returnType)
			errors = append(errors, context.NewLocalError(n.GetToken(), msg))
		} else {
			// happy path: returnExpr == nil && returnType == VOID
		}
	} else {
		if returnType == internal.VOID {
			msg := "function expects no return value, but got return value"
			errors = append(errors, context.NewLocalError(n.Expr.GetToken(), msg))
		} else {
			if n.Expr.GetType() != returnType {
				msg := fmt.Sprintf("function expects return of type %s, got %s", returnType, n.Expr.GetType())
				errors = append(errors, context.NewLocalError(n.Expr.GetToken(), msg))
			} else {
				// happy path: returnExpr != nil && returnType != VOID && returnExpr.Type == returnType
			}
		}
	}
	return true, errors
}

func (n *InvocStmt) ResolveReturns(returnType internal.Type, errors []*context.LocalError) (bool, []*context.LocalError) {
	return false, errors
}
