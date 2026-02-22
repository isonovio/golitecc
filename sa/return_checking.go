package sa

import (
	"golite/ast"
	"golite/context"
)

type ReturnResolver struct {
	errors []*context.CompilerError
}

func NewReturnResolver(errors []*context.CompilerError) *ReturnResolver {
	return &ReturnResolver{errors}
}

func (r *ReturnResolver) Exec(node ast.ReturnProvider) {
	errs := make([]*context.LocalError, 0)
	errs = node.ResolveReturns(errs)
	for _, err := range errs {
		err := context.NewCompilerError(err.Tok.Line, err.Tok.Col, err.Msg, context.RETURN_RESOLVER)
		r.errors = append(r.errors, err)
	}
}

func (r *ReturnResolver) GetErrors() []*context.CompilerError {
	return r.errors
}
