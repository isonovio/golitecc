package llvm

import (
	"golite/ast"
	"strings"
)

type Block interface {
	String() string
	GetLabel() string
	GetNextAvailableRegister() int

	Parents() []Block
	Children() []Block
	Statements() []ast.Statement

	AddChild(Block)
	AddParent(Block)
	AddStatement(ast.Statement)
	AddBranch(stmt *ast.CondStmt, then Block, otherwise Block)
	AddLoop(stmt *ast.LoopStmt, loop Block)
}

type BasicBlock struct {
	children     []Block
	parents      []Block
	statements   []ast.Statement
	instructions []Instruction

	label                 string
	nextAvailableRegister int
}

func (b *BasicBlock) GetNextAvailableRegister() int {
	return b.nextAvailableRegister + 1
}

func (b *BasicBlock) GetLabel() string {
	return b.label
}

func (b *BasicBlock) AddLoop(stmt *ast.LoopStmt, loop Block) {
	b.statements = append(b.statements, stmt)
	b.children = append(b.children, loop)
	loop.AddParent(b)
}

func (b *BasicBlock) AddBranch(stmt *ast.CondStmt, then Block, otherwise Block) {
	b.statements = append(b.statements, stmt)
	b.children = append(b.children, then, otherwise)
	then.AddParent(b)
	otherwise.AddParent(b)
}

func (b *BasicBlock) Statements() []ast.Statement {
	return b.statements
}

func NewBasicBlock(label string, nextRegister int) *BasicBlock {
	return &BasicBlock{make([]Block, 0), make([]Block, 0), make([]ast.Statement, 0),
		nil, label, nextRegister}
}

func (b *BasicBlock) String() string {
	sb := strings.Builder{}
	for _, stmt := range b.statements {
		sb.WriteString(stmt.String() + "\n")
	}
	return sb.String()
}
func (b *BasicBlock) Parents() []Block {
	return b.parents
}
func (b *BasicBlock) Children() []Block {
	return b.children
}

func (b *BasicBlock) AddChild(child Block) {
	b.children = append(b.children, child)
	child.AddParent(b)
}

func (b *BasicBlock) AddParent(parent Block) {
	b.parents = append(b.parents, parent)
}

func (b *BasicBlock) AddStatement(stmt ast.Statement) {
	b.statements = append(b.statements, stmt)
}
