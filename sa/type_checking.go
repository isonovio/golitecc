package sa

import (
	"golite/ast"
	"golite/context"
	"golite/st"
)

type TypeResolver struct {
	errors []*context.CompilerError
	st     st.SymbolTable
}

func NewTypeResolver(errors []*context.CompilerError, st st.SymbolTable) *TypeResolver {
	return &TypeResolver{errors, st}
}

func (r *TypeResolver) Exec(node ast.TypeProvider) {
	errs := make([]*context.LocalError, 0)
	errs = node.ResolveTypes(r.st, errs)
	for _, err := range errs {
		err := context.NewCompilerError(err.Tok.Line, err.Tok.Col, err.Msg, context.TYPE_RESOLVER)
		r.errors = append(r.errors, err)
	}
}

func (r *TypeResolver) GetErrors() []*context.CompilerError {
	return r.errors
}
