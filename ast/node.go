package ast

import (
	"fmt"
	"golite/context"
	"golite/st"
	"golite/token"
)

type Node interface {
	fmt.Stringer
	GetToken() *token.Token

	// perform name resolutin
	ResolveNames(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError

	// first, resolve the types of all expressions
	// invariance: shortcut if cannot resolve the type
	// second, perform type checking
	ResolveTypes(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError
}
