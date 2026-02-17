package llvm

import "fmt"

type Operand int

const (
	Add Operand = iota
	Sub
	Mul
	Div
)

var operandName = map[Operand]string{
	Add: "add",
	Sub: "sub",
	Mul: "mul",
	Div: "div",
}

type Instruction interface {
	isInstruction()
	String() string
}

type LoadInstruction struct {
	targetReg string
	targetTy  LLVMAccessor
	sourceTy  LLVMAccessor
	sourceReg string
}

func (i LoadInstruction) isInstruction() {}
func (i LoadInstruction) String() string {
	return fmt.Sprintf("%s = load %s, %s* %s", i.targetReg, i.targetTy.LLVMInvocation(),
		i.sourceTy.LLVMInvocation(), i.sourceReg)
}

// StoreInstruction
//
//	Take sourceTy and sourceValue (literal or reg) and store
type StoreInstruction struct {
	sourceTy    LLVMAccessor
	sourceValue LLVMAccessor
	destReg     string
}

func (i StoreInstruction) isInstruction() {}
func (i StoreInstruction) String() string {
	return fmt.Sprintf("store %s %s, %s* %s", i.sourceTy.LLVMInvocation(), i.sourceValue.LLVMInvocation(),
		i.sourceTy.LLVMInvocation(), i.destReg)
}

type AllocaInstruction struct {
	destReg string
	destTy  LLVMAccessor
}

func (i AllocaInstruction) isInstruction() {}
func (i AllocaInstruction) String() string {
	return fmt.Sprintf("%s = alloca %s", i.destReg, i.destTy.LLVMInvocation())
}

type ArithmeticInstruction struct {
	operand Operand
	destReg string
	ty      LLVMAccessor
	op1     LLVMAccessor
	op2     LLVMAccessor
}

func (a ArithmeticInstruction) isInstruction() {}
func (a ArithmeticInstruction) String() string {
	return fmt.Sprintf("%s = %s %s %s, %s", a.destReg, operandName[a.operand],
		a.ty.LLVMInvocation(), a.op1.LLVMInvocation(), a.op2.LLVMInvocation())
}
