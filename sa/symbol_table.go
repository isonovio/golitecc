package sa

import (
	"golite/ast"
	"golite/context"
	"golite/st"
)

type SymbolResolver struct {
	errors []*context.CompilerError
}

func NewSymbolResolver(errors []*context.CompilerError) *SymbolResolver {
	return &SymbolResolver{
		errors: errors,
	}
}

func (r *SymbolResolver) Exec(node ast.SymbolProvider) st.SymbolTable {
	table := st.NewGlobalTable()
	errs := make([]*context.LocalError, 0)
	errs = node.ResolveSymbols(table, errs)
	for _, err := range errs {
		err := context.NewCompilerError(err.Tok.Line, err.Tok.Col, err.Msg, context.SYMBOL_RESOLVER)
		r.errors = append(r.errors, err)
	}
	return table
}

func (r *SymbolResolver) GetErrors() []*context.CompilerError {
	return r.errors
}
