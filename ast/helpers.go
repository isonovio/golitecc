package ast

import (
	"golite/internal"
	"golite/token"
	"strings"
)

// nodes defined in this file will not exist in the AST
// they serve to make the parser easier to write

// ------------ Block ------------

type Block struct {
	tok *token.Token

	stmts []Statement
}

func (b *Block) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewBlock(tok *token.Token, stmts []Statement) *Block {
	return &Block{tok: tok, stmts: stmts}
}
func (b *Block) String() string {
	var out strings.Builder
	out.WriteString("{\n")
	for _, stmt := range b.stmts {
		out.WriteString(stmt.String() + "\n")
	}
	out.WriteString("}")
	return out.String()
}
func (b *Block) GetToken() *token.Token {
	return b.tok
}
func (n *Block) GetStmts() []Statement {
	return n.stmts
}

// ------------ BinOpNode ------------

type BinOpNode struct {
	tok *token.Token

	op internal.BinOp
}

func (b *BinOpNode) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewBinOpNode(tok *token.Token, op internal.BinOp) *BinOpNode {
	return &BinOpNode{tok: tok, op: op}
}
func (b *BinOpNode) String() string {
	return internal.BinOpString(b.op)
}
func (b *BinOpNode) GetToken() *token.Token {
	return b.tok
}
func (n *BinOpNode) GetOp() internal.BinOp {
	return n.op
}
