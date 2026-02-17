package llvm

import (
	"fmt"
	"strings"
)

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
	targetReg LLVMAccessor
	targetTy  LLVMAccessor
	sourceTy  LLVMAccessor
	sourceReg LLVMAccessor
}

func (i LoadInstruction) isInstruction() {}
func (i LoadInstruction) String() string {
	return fmt.Sprintf("%s = load %s, %s* %s", i.targetReg.LLVMInvocation(), i.targetTy.LLVMInvocation(),
		i.sourceTy.LLVMInvocation(), i.sourceReg.LLVMInvocation())
}

// StoreInstruction
//
//	Take sourceTy and sourceValue (literal or reg) and store
type StoreInstruction struct {
	sourceTy    LLVMAccessor
	sourceValue LLVMAccessor
	destReg     LLVMAccessor
}

func (i StoreInstruction) isInstruction() {}
func (i StoreInstruction) String() string {
	return fmt.Sprintf("store %s %s, %s* %s", i.sourceTy.LLVMInvocation(), i.sourceValue.LLVMInvocation(),
		i.sourceTy.LLVMInvocation(), i.destReg.LLVMInvocation())
}

type AllocaInstruction struct {
	destReg LLVMAccessor
	destTy  LLVMAccessor
}

func (i AllocaInstruction) isInstruction() {}
func (i AllocaInstruction) String() string {
	str := fmt.Sprintf("%s = alloca %s", i.destReg.LLVMInvocation(), i.destTy.LLVMInvocation())
	switch i.destTy.(type) {
	case *BuiltInDecl:
		//Do nothing
	default:
		str += "*"
	}
	return str
}

type ArithmeticInstruction struct {
	operand Operand
	destReg LLVMAccessor
	ty      LLVMAccessor
	op1     LLVMAccessor
	op2     LLVMAccessor
}

func (a ArithmeticInstruction) isInstruction() {}
func (a ArithmeticInstruction) String() string {
	return fmt.Sprintf("%s = %s %s %s, %s %s", a.destReg.LLVMInvocation(), operandName[a.operand],
		a.ty.LLVMInvocation(), a.op1.LLVMInvocation(), a.ty.LLVMInvocation(), a.op2.LLVMInvocation())
}

type BitcastInstruction struct {
	destReg     LLVMAccessor
	sourceTy    LLVMAccessor
	sourceValue LLVMAccessor
	destTy      LLVMAccessor
}

func (i BitcastInstruction) isInstruction() {}
func (i BitcastInstruction) String() string {
	return fmt.Sprintf("%s = bitcast %s %s to %s", i.destReg.LLVMInvocation(),
		i.sourceTy.LLVMInvocation(), i.sourceValue.LLVMInvocation(), i.destTy.LLVMInvocation())
}

type ReturnInstruction struct {
	returnValue LLVMAccessor
	returnType  LLVMAccessor
}

func (i ReturnInstruction) isInstruction() {}
func (i ReturnInstruction) String() string {
	if i.returnType.LLVMInvocation() == "void" {
		return fmt.Sprintf("return %s", i.returnType.LLVMInvocation())
	}
	return fmt.Sprintf("ret %s %s", i.returnType.LLVMInvocation(), i.returnValue.LLVMInvocation())
}

type FunctionArgumentInstruction struct {
	ty    LLVMAccessor
	value LLVMAccessor
}

func (i FunctionArgumentInstruction) isInstruction() {}
func (i FunctionArgumentInstruction) String() string {
	return fmt.Sprintf("%s %s", i.ty.LLVMInvocation(), i.value.LLVMInvocation())
}

type CallInstruction struct {
	destReg  LLVMAccessor
	function *FunctionDeclaration
	args     []*FunctionArgumentInstruction
}

func (i CallInstruction) isInstruction() {}
func (i CallInstruction) String() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("%s = call %s %s(", i.destReg.LLVMDeclaration(),
		i.function.retTy, i.function.LLVMInvocation()))

	if len(i.args) > 0 {
		for j, arg := range i.args {
			sb.WriteString(arg.String())
			if j < len(i.args)-1 {
				sb.WriteString(", ")
			}
		}
	}
	sb.WriteString(")")
	return sb.String()
}
