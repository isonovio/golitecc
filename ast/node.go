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
	ResolveNames(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError
	ResolveTypes(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError
}
