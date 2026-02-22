package ast

import (
	"golite/context"
	"golite/internal"
	"golite/st"
)

type NameProvider interface {
	ResolveNames(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError
}

// ------------ program ------------

func (n *Program) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, def := range n.typeDefs {
		errors = def.ResolveNames(st, errors)
	}
	for _, decl := range n.varDecls {
		errors = decl.ResolveNames(st, errors)
	}
	for _, def := range n.funcDefs {
		errors = def.ResolveNames(st, errors)
	}

	if _, ok := st.GetFunc("main"); !ok {
		msg := "main function not found"
		errors = append(errors, context.NewLocalError(n.GetToken(), msg))
	}
	return errors
}

// ------------ definitions & declarations ------------

func (n *TypeDef) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	entry, _ := st.GetStruct(n.id)
	for _, field := range n.fields {
		ty, err := field.ty.ResolveNames(st)
		if err != nil {
			errors = append(errors, err)
		}
		entry.SetFieldType(field.id, ty)
	}
	return errors
}

func (n *VarDecl) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	ty, err := n.ty.ResolveNames(st)
	if err != nil {
		errors = append(errors, err)
	}
	for _, id := range n.ids {
		entry, _ := st.GetVar(id)
		entry.SetType(ty)
	}
	return errors
}

func (n *FuncDef) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if n.id == "main" {
		if len(n.args) != 0 {
			msg := "main function cannot have parameters"
			errors = append(errors, context.NewLocalError(n.args[0].GetToken(), msg))
		}
		if n.retTy != nil {
			msg := "main function cannot have return type"
			errors = append(errors, context.NewLocalError(n.retTy.GetToken(), msg))
		}
	}

	entry, _ := st.GetFunc(n.id)
	for _, arg := range n.args {
		ty, err := arg.ty.ResolveNames(st)
		if err != nil {
			errors = append(errors, err)
		}
		entry.SetArgType(arg.id, ty)
	}

	if n.retTy != nil {
		retTy, err := n.retTy.ResolveNames(st)
		if err != nil {
			errors = append(errors, err)
		}
		entry.SetRetType(retTy)
	} else {
		entry.SetRetType(internal.VOID)
	}

	localTable := entry.GetLocalTable()
	for _, decl := range n.varDecls {
		errors = decl.ResolveNames(localTable, errors)
	}

	for _, stmt := range n.stmts {
		errors = stmt.ResolveNames(localTable, errors)
	}
	return errors
}

// ------------ Statements ------------

func (n *AssignStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = n.lval.ResolveNames(st, errors)
	errors = n.rval.ResolveNames(st, errors)
	return errors
}

func (n *PrintStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, expr := range n.exprs {
		errors = expr.ResolveNames(st, errors)
	}
	return errors
}

func (r *ReadStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = r.lval.ResolveNames(st, errors)
	return errors
}

func (n *DeleteStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = n.expr.ResolveNames(st, errors)
	return errors
}

func (n *CondStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = n.cond.ResolveNames(st, errors)
	for _, stmt := range n.brThen {
		errors = stmt.ResolveNames(st, errors)
	}
	for _, stmt := range n.brElse {
		errors = stmt.ResolveNames(st, errors)
	}
	return errors
}

func (n *LoopStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = n.cond.ResolveNames(st, errors)
	for _, stmt := range n.body {
		errors = stmt.ResolveNames(st, errors)
	}
	return errors
}

func (n *ReturnStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if n.expr != nil {
		errors = n.expr.ResolveNames(st, errors)
	}
	return errors
}

func (i *InvocStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = i.expr.ResolveNames(st, errors)
	return errors
}

// ------------ Expressions ------------

func (n *InvocExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if _, ok := st.GetFunc(n.fn); !ok {
		errors = append(errors, context.NewLocalError(n.GetToken(), "function is not defined: "+n.fn))
	}
	for _, arg := range n.args {
		errors = arg.ResolveNames(st, errors)
	}
	return errors
}

func (n *FieldExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = n.expr.ResolveNames(st, errors)
	return errors
}

func (n *NewptrExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if _, ok := st.GetStruct(n.id); !ok {
		errors = append(errors, context.NewLocalError(n.GetToken(), "type is not defined: "+n.id))
	}
	return errors
}

func (n *VarExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if _, ok := st.GetVar(n.id); !ok {
		errors = append(errors, context.NewLocalError(n.GetToken(), "variable is not declared: "+n.id))
	}
	return errors
}

func (n *BinaryExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = n.lhs.ResolveNames(st, errors)
	errors = n.rhs.ResolveNames(st, errors)
	return errors
}

func (n *UnaryExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = n.expr.ResolveNames(st, errors)
	return errors
}

// ------------ Literal ------------

func (*IntLit) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (*BoolLit) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (*NilLit) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

// ------------ types ------------

func (n *IntType) ResolveNames(st st.SymbolTable) (internal.Type, *context.LocalError) {
	return internal.INT, nil
}

func (n *BoolType) ResolveNames(st st.SymbolTable) (internal.Type, *context.LocalError) {
	return internal.BOOL, nil
}

func (n *StructPtrType) ResolveNames(st st.SymbolTable) (internal.Type, *context.LocalError) {
	if entry, ok := st.GetStruct(n.id); !ok {
		return nil, context.NewLocalError(n.GetToken(), "type is not defined: "+n.id)
	} else {
		return entry.GetPtrType(), nil
	}
}
