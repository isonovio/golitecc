package llvm

import (
	"golite/ast"
	"golite/internal"
	"strings"
)

type Block interface {
	String() string
	GetLabel() string

	Parents() []Block
	Children() []Block
	Statements() []ast.Statement

	AddChild(Block)
	AddParent(Block)
	AddStatement(ast.Statement, *Program, *FunctionDeclaration)
	AddInstruction(register *Register)
	AddBranch(stmt *ast.CondStmt, then Block, otherwise Block, program *Program, funcName *FunctionDeclaration)
	AddLoop(stmt *ast.LoopStmt, loop Block, program *Program, funcName *FunctionDeclaration)
}

type BasicBlock struct {
	children     []Block
	parents      []Block
	statements   []ast.Statement
	instructions []Instruction

	label string
}

func (b *BasicBlock) GetLabel() string {
	return b.label
}

func (b *BasicBlock) AddLoop(stmt *ast.LoopStmt, loop Block, program *Program, funcName *FunctionDeclaration) {
	b.statements = append(b.statements, stmt)
	b.children = append(b.children, loop)
	loop.AddParent(b)
}

func (b *BasicBlock) AddBranch(stmt *ast.CondStmt, then Block, otherwise Block, program *Program, funcName *FunctionDeclaration) {
	b.statements = append(b.statements, stmt)
	b.children = append(b.children, then, otherwise)
	then.AddParent(b)
	otherwise.AddParent(b)
}

func (b *BasicBlock) Statements() []ast.Statement {
	return b.statements
}

func NewBasicBlock(label string) *BasicBlock {
	return &BasicBlock{make([]Block, 0), make([]Block, 0), make([]ast.Statement, 0),
		nil, label}
}

func (b *BasicBlock) String() string {
	sb := strings.Builder{}
	for _, instr := range b.instructions {
		sb.WriteString("\t" + instr.String() + "\n")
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

func (b *BasicBlock) AddInstruction(register *Register) {
	b.instructions = append(b.instructions, NewAllocaInstruction(register))
}

func (b *BasicBlock) AddParent(parent Block) {
	b.parents = append(b.parents, parent)
}

func (b *BasicBlock) AddStatement(stmt ast.Statement, program *Program, funcName *FunctionDeclaration) {
	b.statements = append(b.statements, stmt)
	switch st := stmt.(type) {
	case *ast.AssignStmt:
		memory := ResolveExpr(st.Rval, program, b, funcName)
		b.instructions = append(b.instructions, &StoreInstruction{
			sourceTy:    memory.GetType(),
			sourceValue: memory,
			destReg:     funcName.variableDeclarations[st.Lval.String()],
		})
	case *ast.ReturnStmt:
		memory := ResolveExpr(st.Expr, program, b, funcName)
		b.instructions = append(b.instructions, NewReturnInstruction(memory))
	}

}

// ResolveExpr
//
//	Resolves any operations preceding statement resolution and returns the memory location most recently set.
func ResolveExpr(expr ast.Expression, program *Program, b *BasicBlock, name *FunctionDeclaration) Memory {
	var nextTarget Memory = nil
	switch exp := expr.(type) {
	case *ast.BinaryExpr:
		lhs := ResolveExpr(exp.Lhs, program, b, name)
		rhs := ResolveExpr(exp.Rhs, program, b, name)
		nextTarget = &Register{
			reg: program.NextAvailableRegister(),
			ty:  ResolveTypeDeclLLVMFromSt(exp.Type, program.TypeDeclarations),
		}
		b.instructions = append(b.instructions, NewArithmeticInstruction(exp.GetBinOp(), nextTarget, lhs, rhs))
	case *ast.UnaryExpr:
		lhs := ResolveExpr(exp.Expr, program, b, name)
		nextTarget = &Register{
			reg: program.NextAvailableRegister(),
			ty:  ResolveTypeDeclLLVMFromSt(exp.Type, program.TypeDeclarations),
		}
		b.instructions = append(b.instructions, NewUnaryBooleanInstruction(exp.GetUnOp(), nextTarget, lhs))
		if exp.GetUnOp() == internal.NOT {
			nextTarget = lhs
		}
	case *ast.VarExpr:
		nextTarget = &Register{
			reg: program.NextAvailableRegister(),
			ty:  ResolveTypeDeclLLVMFromSt(exp.Type, program.TypeDeclarations),
		}
		b.instructions = append(b.instructions, NewLoadInstruction(nextTarget, name.variableDeclarations[exp.Id]))
	case *ast.NilLit:
		nextTarget = &Literal{
			lit: exp.String(),
			ty:  NULL,
		}
	case *ast.IntLit:
		nextTarget = &Literal{
			lit: exp.String(),
			ty:  I64,
		}
	case *ast.BoolLit:
		boolLit := "1"
		if exp.String() == "false" {
			boolLit = "0"
		}
		nextTarget = &Literal{
			lit: boolLit,
			ty:  I64,
		}
	}

	return nextTarget

}
