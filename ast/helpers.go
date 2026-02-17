package ast

import (
	"bytes"
	"golite/internal"
	"golite/token"
)

// nodes defined in this file will not exist in the AST
// they serve to make the parser easier to write

// ------------ Block ------------

type Block struct {
	*token.Token
	Stmts []Statement
}

func NewBlock(tok *token.Token, stmts []Statement) *Block {
	return &Block{tok, stmts}
}
func (b *Block) String() string {
	var out bytes.Buffer
	out.WriteString("{\n")
	for _, stmt := range b.Stmts {
		out.WriteString(stmt.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}
func (b *Block) GetToken() *token.Token {
	return b.Token
}

// ------------ BinOpNode ------------

type BinOpNode struct {
	*token.Token
	Op internal.BinOp
}

func NewBinOpNode(tok *token.Token, op internal.BinOp) *BinOpNode {
	return &BinOpNode{tok, op}
}
func (b *BinOpNode) String() string {
	return internal.BinOpString(b.Op)
}
func (b *BinOpNode) GetToken() *token.Token {
	return b.Token
}
