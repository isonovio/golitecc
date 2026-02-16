package sa

import (
	"golite/context"
	"golite/st"
	"golite/token"
)

type SymbolResolver struct {
	errors []*context.CompilerError
}

func NewSymbolResolver(errors []*context.CompilerError) *SymbolResolver {
	return &SymbolResolver{
		errors: errors,
	}
}

func (r *SymbolResolver) Exec(node SymbolProvider) st.SymbolTable {
	table := st.NewGlobalTable()
	errs := make([]*context.LocalError, 0)
	errs = node.ResolveSymbols(table, errs)
	for _, err := range errs {
		err := &context.CompilerError{
			Line:   err.Tok.Line,
			Column: err.Tok.Col,
			Phase:  context.SYMBOL_RESOLVER,
			Msg:    err.Msg,
		}

		r.errors = append(r.errors, err)
	}
	return table
}

func (r *SymbolResolver) GetErrors() []*context.CompilerError {
	return r.errors
}

func (r *SymbolResolver) NewError(tok token.Token, msg string) {
	err := &context.CompilerError{
		Line:   tok.Line,
		Column: tok.Col,
		Phase:  context.SYMBOL_RESOLVER,
		Msg:    msg,
	}
	r.errors = append(r.errors, err)
}

type SymbolProvider interface {
	ResolveSymbols(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError
}
