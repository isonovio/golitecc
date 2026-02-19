package ast

import (
	"golite/context"
	"golite/internal"
	"golite/st"
)

type SymbolProvider interface {
	ResolveSymbols(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError
}

func (p *Program) ResolveSymbols(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, decl := range p.TypeDecls {
		fields := make(map[string]internal.Type)
		fieldNames := make([]string, len(decl.Fields))
		for i, fieldDecl := range decl.Fields {
			if _, ok := fields[fieldDecl.Id]; ok {
				err := context.NewLocalError(fieldDecl.GetToken(), "field is already defined: "+fieldDecl.Id)
				errors = append(errors, err)
			}
			fields[fieldDecl.Id] = fieldDecl.Ty.GetType()
			fieldNames[i] = fieldDecl.Id
		}
		if ok := table.AddStruct(decl.Id, decl.Token, fields, fieldNames); !ok {
			err := context.NewLocalError(decl.GetToken(), "type is already defined: "+decl.Id)
			errors = append(errors, err)
		}
	}
	for _, decl := range p.VarDecls {
		for _, id := range decl.Ids {
			if ok := table.AddVar(id, decl.Token, decl.Ty.GetType()); !ok {
				err := context.NewLocalError(decl.GetToken(), "variable is already defined: "+id)
				errors = append(errors, err)
			}
		}
	}
	for _, decl := range p.FuncDecls {
		params := make(map[string]internal.Type)
		paramNames := make([]string, len(decl.Params))
		localTable := st.NewLocalTable(table)
		for i, paramDecl := range decl.Params {
			if _, ok := params[paramDecl.Id]; ok {
				err := context.NewLocalError(paramDecl.GetToken(), "param is already defined: "+paramDecl.Id)
				errors = append(errors, err)
			}
			params[paramDecl.Id] = paramDecl.Ty.GetType()
			paramNames[i] = paramDecl.Id
			localTable.AddVar(paramDecl.Id, paramDecl.Token, paramDecl.Ty.GetType())
		}

		var returnType internal.Type
		if decl.RetType != nil {
			returnType = decl.RetType.GetType()
		} else {
			returnType = internal.VOID
		}

		errors = decl.ResolveSymbols(localTable, errors)

		if ok := table.AddFunc(decl.Id, decl.Token, params, paramNames, returnType, localTable); !ok {
			err := context.NewLocalError(decl.GetToken(), "function is already defined: "+decl.Id)
			errors = append(errors, err)
		}
	}

	return errors
}

func (d *FuncDecl) ResolveSymbols(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, decl := range d.VarDecls {
		for _, id := range decl.Ids {
			if ok := table.AddVar(id, decl.Token, decl.Ty.GetType()); !ok {
				err := context.NewLocalError(decl.GetToken(), "variable is already defined: "+id)
				errors = append(errors, err)
			}
		}
	}
	return errors
}
