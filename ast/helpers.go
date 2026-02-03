package ast

import (
	"bytes"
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

// ------------ BinOpNode ------------

type BinOpNode struct {
	*token.Token
	Op BinOp
}

func NewBinOpNode(tok *token.Token, op BinOp) *BinOpNode {
	return &BinOpNode{tok, op}
}
func (b *BinOpNode) String() string {
	return BinOpString(b.Op)
}
