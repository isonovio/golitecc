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
	localErr := node.ResolveSymbols(table)
	if localErr != nil {
		err := &context.CompilerError{
			Line:   localErr.Tok.Line,
			Column: localErr.Tok.Col,
			Phase:  context.SYMBOL_RESOLVER,
			Msg:    localErr.Msg,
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
	ResolveSymbols(table st.SymbolTable) *context.LocalError
}
