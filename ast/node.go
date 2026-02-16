package ast

import (
	"fmt"
	"golite/context"
	"golite/st"
)

type Node interface {
	fmt.Stringer
	ResolveNames(table st.SymbolTable, errors []*context.LocalError) []*context.LocalError
}
