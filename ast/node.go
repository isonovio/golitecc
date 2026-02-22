package ast

import (
	"fmt"
	"golite/token"
)

type Node interface {
	fmt.Stringer
	GetToken() *token.Token
}
