package ast

import (
	"fmt"
	"golite/context"
	"golite/internal"
	"golite/st"
	"strings"
)

type TypeProvider interface {
	// resolve the types of all expressions
	// invariance: shortcut if cannot resolve the type
	ResolveTypes(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError
}

// ------------ Program ------------

func (n *Program) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, decl := range n.funcDefs {
		errors = decl.ResolveTypes(st, errors)
	}
	return errors
}

// ------------ Declarations ------------

func (n *FuncDef) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	entry, _ := st.GetFunc(n.id)
	localTable := entry.GetLocalTable()
	for _, stmt := range n.stmts {
		errors = stmt.ResolveTypes(localTable, entry.GetRetType(), errors)
	}

	return errors
}

// ------------ Statements ------------

func (n *AssignStmt) ResolveTypes(st st.SymbolTable, retTy internal.Type, errors []*context.LocalError) []*context.LocalError {
	if err := n.lval.ResolveTypes(st, nil); err != nil {
		return append(errors, err)
	}
	ty := n.lval.GetType()
	if ty == nil {
		err := context.NewLocalError(n.lval.GetToken(), "cannot infer type for nil")
		return append(errors, err)
	}

	if err := n.rval.ResolveTypes(st, ty); err != nil {
		return append(errors, err)
	}
	return errors
}

func (n *PrintStmt) ResolveTypes(st st.SymbolTable, retTy internal.Type, errors []*context.LocalError) []*context.LocalError {
	numPlaceholders := strings.Count(n.fmtStr, "%d")
	if numPlaceholders != len(n.exprs) {
		msg := fmt.Sprintf("number of placeholders (%d) does not match number of expressions (%d)", numPlaceholders, len(n.exprs))
		errors = append(errors, context.NewLocalError(n.tok, msg))
	}

	for _, expr := range n.exprs {
		if err := expr.ResolveTypes(st, internal.INT); err != nil {
			errors = append(errors, err)
		}
	}
	return errors
}

func (r *ReadStmt) ResolveTypes(st st.SymbolTable, retTy internal.Type, errors []*context.LocalError) []*context.LocalError {
	if err := r.lval.ResolveTypes(st, internal.INT); err != nil {
		return append(errors, err)
	}
	return errors
}

func (n *DeleteStmt) ResolveTypes(st st.SymbolTable, retTy internal.Type, errors []*context.LocalError) []*context.LocalError {
	if err := n.expr.ResolveTypes(st, nil); err != nil {
		return append(errors, err)
	}
	ty := n.expr.GetType()
	if ty == nil {
		return append(errors, cannotInfer(n.expr))
	}
	if _, ok := ty.(*internal.StructPtrType); !ok {
		err := context.NewLocalError(n.expr.GetToken(), "not a struct pointer")
		return append(errors, err)
	}
	return errors
}

func (n *CondStmt) ResolveTypes(st st.SymbolTable, retTy internal.Type, errors []*context.LocalError) []*context.LocalError {
	if err := n.cond.ResolveTypes(st, internal.BOOL); err != nil {
		errors = append(errors, err)
	}

	for _, stmt := range n.brThen {
		errors = stmt.ResolveTypes(st, retTy, errors)
	}
	for _, stmt := range n.brElse {
		errors = stmt.ResolveTypes(st, retTy, errors)
	}

	return errors
}

func (n *LoopStmt) ResolveTypes(st st.SymbolTable, retTy internal.Type, errors []*context.LocalError) []*context.LocalError {
	if err := n.cond.ResolveTypes(st, internal.BOOL); err != nil {
		errors = append(errors, err)
	}

	for _, stmt := range n.body {
		errors = stmt.ResolveTypes(st, retTy, errors)
	}
	return errors
}

func (n *ReturnStmt) ResolveTypes(st st.SymbolTable, retTy internal.Type, errors []*context.LocalError) []*context.LocalError {
	if n.expr != nil && retTy != internal.VOID {
		if err := n.expr.ResolveTypes(st, retTy); err != nil {
			return append(errors, err)
		} // else: happy path
	} else if n.expr == nil && retTy != internal.VOID {
		err := context.NewLocalError(n.GetToken(), "missing return value")
		return append(errors, err)
	} else if n.expr != nil && retTy == internal.VOID {
		err := context.NewLocalError(n.GetToken(), "function does not take return value")
		return append(errors, err)
	} // else n.expr == nil && retTy == VOID: happy path
	return errors
}

func (n *InvocStmt) ResolveTypes(st st.SymbolTable, retTy internal.Type, errors []*context.LocalError) []*context.LocalError {
	if err := n.expr.ResolveTypes(st, nil); err != nil {
		return append(errors, err)
	}
	if n.expr.GetType() == nil {
		return append(errors, cannotInfer(n.expr))
	}
	return errors
}

// ------------ Expressions ------------

func (n *InvocExpr) ResolveTypes(st st.SymbolTable, retTy internal.Type) *context.LocalError {
	entry, _ := st.GetFunc(n.fn)

	argTypes := entry.GetArgTypes()
	if len(argTypes) != len(n.args) {
		msg := fmt.Sprintf("function %s expects %d arguments, but %d were provided", n.fn, len(argTypes), len(n.args))
		return context.NewLocalError(n.GetToken(), msg)
	}
	for i, arg := range n.args {
		if err := arg.ResolveTypes(st, argTypes[i]); err != nil {
			return err
		}
	}

	n.ty = entry.GetRetType()
	if retTy != nil && retTy != n.ty {
		return typeMismatch(n, retTy, n.ty)
	}

	return nil
}

func (n *FieldExpr) ResolveTypes(st st.SymbolTable, retTy internal.Type) *context.LocalError {
	if err := n.expr.ResolveTypes(st, nil); err != nil {
		return err
	}
	exprTy := n.expr.GetType()
	if exprTy == nil {
		return cannotInfer(n.expr)
	}
	structTy, ok := exprTy.(*internal.StructPtrType)
	if !ok {
		msg := fmt.Sprintf("type %s is not a struct pointer", exprTy.String())
		return context.NewLocalError(n.GetToken(), msg)
	}
	entry, _ := st.GetStruct(structTy.GetIdent())
	fieldTy, ok := entry.GetField(n.field)
	if !ok {
		msg := fmt.Sprintf("type %s has no field %s", structTy.GetIdent(), n.field)
		return context.NewLocalError(n.GetToken(), msg)
	}
	n.ty = fieldTy
	if retTy != nil && retTy != n.ty {
		return typeMismatch(n, retTy, n.ty)
	}
	return nil
}

func (n *NewptrExpr) ResolveTypes(st st.SymbolTable, retTy internal.Type) *context.LocalError {
	entry, _ := st.GetStruct(n.id)
	n.ty = entry.GetPtrType()
	if retTy != nil && retTy != n.ty {
		return typeMismatch(n, retTy, n.ty)
	}
	return nil
}

func (n *VarExpr) ResolveTypes(st st.SymbolTable, retTy internal.Type) *context.LocalError {
	entry, _ := st.GetVar(n.id)
	n.ty = entry.GetType()
	if retTy != nil && retTy != n.ty {
		return typeMismatch(n, retTy, n.ty)
	}
	return nil
}

func (n *BinaryExpr) ResolveTypes(st st.SymbolTable, retTy internal.Type) *context.LocalError {
	if err := n.lhs.ResolveTypes(st, nil); err != nil {
		return err
	}
	opTy := n.lhs.GetType()
	if opTy != nil {
		if err := n.rhs.ResolveTypes(st, opTy); err != nil {
			return err
		}
	} else {
		if err := n.rhs.ResolveTypes(st, nil); err != nil {
			return err
		}
		opTy = n.rhs.GetType()
		if opTy == nil {
			return cannotInfer(n.lhs)
		}
		if err := n.lhs.ResolveTypes(st, opTy); err != nil {
			return err
		}
	}

	resultTy, ok := internal.BinOpAllowType(n.op, opTy)
	if !ok {
		msg := fmt.Sprintf("binary operator %s does not allow operants of type %s", internal.BinOpString(n.op), opTy.String())
		return context.NewLocalError(n.GetToken(), msg)
	}

	n.ty = resultTy
	if retTy != nil && retTy != n.ty {
		return typeMismatch(n, retTy, n.ty)
	}
	return nil
}

func (n *UnaryExpr) ResolveTypes(st st.SymbolTable, retTy internal.Type) *context.LocalError {
	if err := n.expr.ResolveTypes(st, nil); err != nil {
		return err
	}
	exprTy := n.expr.GetType()
	if exprTy == nil {
		return cannotInfer(n.expr)
	}

	resultTy, ok := internal.UnOpAllowType(n.op, exprTy)
	if !ok {
		msg := fmt.Sprintf("unary operator %s does not allow operant of type %s", internal.UnOpString(n.op), exprTy.String())
		return context.NewLocalError(n.GetToken(), msg)
	}

	n.ty = resultTy
	if retTy != nil && retTy != n.ty {
		return typeMismatch(n, retTy, n.ty)
	}

	return nil
}

// ------------ literals ------------

func (n *IntLit) ResolveTypes(st st.SymbolTable, retTy internal.Type) *context.LocalError {
	if retTy != nil && retTy != internal.INT {
		return typeMismatch(n, retTy, internal.INT)
	}
	return nil
}

func (n *BoolLit) ResolveTypes(st st.SymbolTable, retTy internal.Type) *context.LocalError {
	if retTy != nil && retTy != internal.BOOL {
		return typeMismatch(n, retTy, internal.BOOL)
	}
	return nil
}

func (n *NilLit) ResolveTypes(st st.SymbolTable, retTy internal.Type) *context.LocalError {
	if retTy != nil {
		n.ty = retTy
	}
	return nil
}

// ------------ utils ------------

func cannotInfer(n Node) *context.LocalError {
	return context.NewLocalError(n.GetToken(), "cannot infer type for nil")
}

func typeMismatch(n Node, expected internal.Type, actual internal.Type) *context.LocalError {
	msg := fmt.Sprintf("type mismatch: expected %s, got %s", expected.String(), actual.String())
	return context.NewLocalError(n.GetToken(), msg)
}
