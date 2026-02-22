package ast

import (
	"golite/context"
	"golite/st"
)

type SymbolProvider interface {
	ResolveSymbols(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError
}

func (n *Program) ResolveSymbols(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, def := range n.typeDefs {
		errors = def.ResolveSymbols(st, errors)
	}
	// declare variables
	for _, decl := range n.varDecls {
		errors = decl.ResolveSymbols(st, errors)
	}
	// declare + define functions
	for _, def := range n.funcDefs {
		errors = def.ResolveSymbols(st, errors)
	}

	return errors
}

func (n *TypeDef) ResolveSymbols(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	entry, ok := st.AddStruct(n.id)
	if !ok {
		err := context.NewLocalError(n.GetToken(), "type is already defined: "+n.id)
		return append(errors, err)
	}
	for _, field := range n.fields {
		ok := entry.AddField(field.id)
		if !ok {
			err := context.NewLocalError(field.GetToken(), "field is already defined: "+field.id)
			errors = append(errors, err)
		}
	}
	return errors
}

func (n *VarDecl) ResolveSymbols(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, id := range n.ids {
		_, ok := st.AddVar(id)
		if !ok {
			err := context.NewLocalError(n.GetToken(), "variable is already defined: "+id)
			errors = append(errors, err)
		}
	}
	return errors
}

func (n *FuncDef) ResolveSymbols(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	entry, ok := st.AddFunc(n.id)
	if !ok {
		err := context.NewLocalError(n.GetToken(), "function is already defined: "+n.id)
		return append(errors, err)
	}

	for _, paramDecl := range n.args {
		ok := entry.AddArg(paramDecl.id)
		if !ok {
			err := context.NewLocalError(paramDecl.GetToken(), "argument is already defined: "+paramDecl.id)
			errors = append(errors, err)
		}
	}

	localTable := entry.GetLocalTable()
	for _, decl := range n.varDecls {
		errors = decl.ResolveSymbols(localTable, errors)
	}

	return errors
}
