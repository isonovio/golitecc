package sa

import (
	"golite/ast"
	"golite/context"
	"golite/st"
)

type NameResolver struct {
	errors []*context.CompilerError
	st     st.SymbolTable
}

func NewNameResolver(errors []*context.CompilerError, st st.SymbolTable) *NameResolver {
	return &NameResolver{errors, st}
}

func (r *NameResolver) Exec(node ast.NameProvider) {
	errs := make([]*context.LocalError, 0)
	errs = node.ResolveNames(r.st, errs)
	for _, err := range errs {
		err := &context.CompilerError{
			Line:   err.Tok.Line,
			Column: err.Tok.Col,
			Phase:  context.NAME_RESOLVER,
			Msg:    err.Msg,
		}
		r.errors = append(r.errors, err)
	}
}

func (r *NameResolver) GetErrors() []*context.CompilerError {
	return r.errors
}
