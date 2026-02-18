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
	AddStatement(ast.Statement, *Program, *FunctionDeclaration) Block
	AddInstruction(instruction Instruction)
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

func (b *BasicBlock) AddInstruction(instruction Instruction) {
	b.instructions = append(b.instructions, instruction)
}

func (b *BasicBlock) AddParent(parent Block) {
	b.parents = append(b.parents, parent)
}

func (b *BasicBlock) AddStatement(stmt ast.Statement, program *Program, funcName *FunctionDeclaration) Block {
	b.statements = append(b.statements, stmt)
	switch st := stmt.(type) {
	case *ast.AssignStmt:
		var destReg Memory = funcName.variableDeclarations[st.Lval.String()]
		switch st.Lval.(type) {
		case *ast.FieldExpr:
			destReg = ResolveExpr(st.Lval, program, b, funcName)
		default:
			destReg = funcName.variableDeclarations[st.Lval.String()]
		}
		memory := ResolveExpr(st.Rval, program, b, funcName)
		b.instructions = append(b.instructions, &StoreInstruction{
			sourceTy:    memory.GetType(),
			sourceValue: memory,
			destReg:     destReg,
		})
		return b
	case *ast.ReturnStmt:
		memory := ResolveExpr(st.Expr, program, b, funcName)
		b.instructions = append(b.instructions, NewStoreInstruction(funcName.returnAddress, memory))
		funcName.DeferReturnStatement(funcName.returnAddress, b)
		//b.instructions = append(b.instructions, NewReturnInstruction(memory))
		return b
	case *ast.PrintStmt:
		name := program.NextAvailableConstantString()
		program.ConstantStrings[name] = NewStringConstantDeclaration(st.GetFmtStr(), name)
		var memory []Memory = make([]Memory, 0)
		for _, expr := range st.Exprs {
			memory = append(memory, ResolveExpr(expr, program, b, funcName))
		}
		b.instructions = append(b.instructions, NewCallPrintfInstruction(program.ConstantStrings[name], memory))
		return b
	case *ast.ReadStmt:
		var memory Memory
		obj, ok := funcName.variableDeclarations[st.Lval.String()]
		if !ok {
			obj, ok := funcName.parameters[st.Lval.String()]
			if !ok {
				obj := program.VariableDeclarations[st.Lval.String()]
				memory = obj
			} else {
				memory = obj
			}
		} else {
			memory = obj
		}
		b.instructions = append(b.instructions, NewCallScanfInstruction(memory))
		return b
	case *ast.DeleteStmt:
		memory := ResolveExpr(st.Expr, program, b, funcName)
		freeMemory := NewRegister(program.NextAvailableRegister(), I8Star)
		b.instructions = append(b.instructions, NewBitcastInstruction(freeMemory, memory))
		b.instructions = append(b.instructions, NewCallFreeInstruction(freeMemory))
		return b
	case *ast.CondStmt:
		//Create Then/Else/Reduce
		enter := NewBasicBlock(program.NextAvailableLabel())
		then := NewBasicBlock(program.NextAvailableLabel())
		otherwise := NewBasicBlock(program.NextAvailableLabel())
		exit := NewBasicBlock(program.NextAvailableLabel())

		//Register these blocks with the printer - May be redundant
		program.LabelDeclarations[enter.GetLabel()] = NewLabelDeclaration(enter)
		program.LabelDeclarations[then.GetLabel()] = NewLabelDeclaration(then)
		program.LabelDeclarations[otherwise.GetLabel()] = NewLabelDeclaration(otherwise)
		program.LabelDeclarations[exit.GetLabel()] = NewLabelDeclaration(exit)

		b.instructions = append(b.instructions, NewDirectBranchInstruction(enter))
		b.AddChild(enter)

		//Recursively Build on Then/Else
		ProcessAstStatements(st.Then, then, program.LabelDeclarations, program, funcName)
		ProcessAstStatements(st.Else, otherwise, program.LabelDeclarations, program, funcName)
		then.instructions = append(then.instructions, NewDirectBranchInstruction(exit))
		otherwise.instructions = append(otherwise.instructions, NewDirectBranchInstruction(exit))

		//Add build branches to control block as child.
		enter.AddBranch(st, then, otherwise, program, funcName)
		then.AddChild(exit)
		otherwise.AddChild(exit)
		memory := ResolveExpr(st.Cond, program, enter, funcName)
		enter.instructions = append(enter.instructions, NewBranchInstruction(memory, then, otherwise))
		return exit
	}
	return b
}

// ResolveExpr
//
//	Resolves any operations preceding statement resolution and returns the memory location most recently set.
func ResolveExpr(expr ast.Expression, program *Program, b *BasicBlock, functionDeclaration *FunctionDeclaration) Memory {
	var nextTarget Memory = nil
	switch exp := expr.(type) {
	case *ast.BinaryExpr:
		lhs := ResolveExpr(exp.Lhs, program, b, functionDeclaration)
		rhs := ResolveExpr(exp.Rhs, program, b, functionDeclaration)
		nextTarget = &Register{
			reg: program.NextAvailableRegister(),
			ty:  ResolveTypeDeclLLVMFromSt(exp.Type, program.TypeDeclarations),
		}
		var instruction Instruction
		if exp.GetBinOp() == internal.PLUS || exp.GetBinOp() == internal.MINUS ||
			exp.GetBinOp() == internal.MUL || exp.GetBinOp() == internal.DIV {
			instruction = NewArithmeticInstruction(exp.GetBinOp(), nextTarget, lhs, rhs)
		} else {
			instruction = NewICMPInstruction(exp.GetBinOp(), nextTarget, lhs, rhs)
		}
		b.instructions = append(b.instructions, instruction)
	case *ast.UnaryExpr:
		lhs := ResolveExpr(exp.Expr, program, b, functionDeclaration)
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
		var variable Memory = program.ResolveScopedVariable(exp.Id, functionDeclaration)
		b.instructions = append(b.instructions, NewLoadInstruction(nextTarget, variable))
	case *ast.NewptrExpr:
		mallocTarget := &Register{
			reg: program.NextAvailableRegister(),
			ty:  I8Star,
		}
		b.instructions = append(b.instructions, NewCallMallocInstruction(program.TypeDeclarations[exp.Ty], mallocTarget))
		bitcastTarget := &Register{
			reg: program.NextAvailableRegister(),
			ty:  ResolveTypeDeclLLVMFromSt(exp.Type, program.TypeDeclarations),
		}
		b.instructions = append(b.instructions, NewBitcastInstruction(bitcastTarget, mallocTarget))
		nextTarget = bitcastTarget
	case *ast.FieldExpr:
		var memory Memory = ResolveExpr(exp.Expr, program, b, functionDeclaration)
		switch ty := memory.GetType().(type) {
		case *StructDecl:
			nextTarget = &Register{
				reg: program.NextAvailableRegister(),
				ty:  ResolveTypeDeclLLVMFromSt(exp.Type, program.TypeDeclarations),
			}
			var fieldRegister = program.ResolveStructField(exp.Field, ty.StructEntry.Name)
			b.instructions = append(b.instructions, NewGetElementPrtInstruction(nextTarget, memory, 0, fieldRegister.offset))
		default:
			nextTarget = nil
		}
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
