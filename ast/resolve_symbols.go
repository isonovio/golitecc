package ast

import (
	"golite/context"
	"golite/internal"
	"golite/st"
)

func (p *Program) ResolveSymbols(table st.SymbolTable) *context.LocalError {
	for _, decl := range p.TypeDecls {
		fields := make(map[string]internal.Type)
		for _, fieldDecl := range decl.Fields {
			if _, ok := fields[fieldDecl.Id]; ok {
				return context.NewLocalError(*fieldDecl.Token, "field is already defined: "+fieldDecl.Id)
			}
			fields[fieldDecl.Id] = fieldDecl.Ty.GetType()
		}
		if ok := table.AddStruct(decl.Id, decl.Token, fields); !ok {
			return context.NewLocalError(*decl.Token, "type is already defined: "+decl.Id)
		}
	}
	for _, decl := range p.Vardecls {
		for _, id := range decl.Ids {
			if ok := table.AddVar(id, decl.Token, decl.Ty.GetType()); !ok {
				return context.NewLocalError(*decl.Token, "variable already defined: "+id)
			}
		}
	}
	for _, decl := range p.FuncDecls {
		params := make(map[string]internal.Type)
		localTable := st.NewLocalTable(table)
		for _, paramDecl := range decl.Params {
			if _, ok := params[paramDecl.Id]; ok {
				return context.NewLocalError(*paramDecl.Token, "param is already defined: "+paramDecl.Id)
			}
			params[paramDecl.Id] = paramDecl.Ty.GetType()
			localTable.AddVar(paramDecl.Id, paramDecl.Token, paramDecl.Ty.GetType())
		}

		var returnType internal.Type
		if decl.RetType != nil {
			returnType = decl.RetType.GetType()
		} else {
			returnType = nil
		}

		if err := decl.ResolveSymbols(localTable); err != nil {
			return err
		}

		if ok := table.AddFunc(decl.Id, decl.Token, params, returnType, localTable); !ok {
			return context.NewLocalError(*decl.Token, "function is already defined: "+decl.Id)
		}
	}
	return nil
}

func (d *FuncDecl) ResolveSymbols(table st.SymbolTable) *context.LocalError {
	for _, decl := range d.Vardecls {
		for _, id := range decl.Ids {
			if ok := table.AddVar(id, decl.Token, decl.Ty.GetType()); !ok {
				return context.NewLocalError(*decl.Token, "variable already defined: "+id)
			}
		}
	}
	return nil
}
