package llvm

import (
	"fmt"
	"golite/internal"
	"strings"
)

type Operand int

const (
	Add Operand = iota
	Sub
	Mul
	Div
	And

	Or
	Nand
	Not
	Xor
	Neg
)

var operandName = map[Operand]string{
	Add: "add",
	Sub: "sub",
	Mul: "mul",
	Div: "div",

	And:  "and",
	Or:   "or",
	Nand: "nand",
	Not:  "not",
	Xor:  "xor",
	Neg:  "neg",
}

type Instruction interface {
	isInstruction()
	String() string
}

type LoadInstruction struct {
	targetReg Memory
	targetTy  LLVMAccessor
	sourceTy  LLVMAccessor
	sourceReg Memory
}

func (i LoadInstruction) isInstruction() {}
func (i LoadInstruction) String() string {
	return fmt.Sprintf("%s = load %s, %s* %s", i.targetReg.LLVMInvocation(), i.targetTy.LLVMInvocation(),
		i.sourceTy.LLVMInvocation(), i.sourceReg.LLVMInvocation())
}
func NewLoadInstruction(targetReg Memory, sourceReg Memory) *LoadInstruction {
	return &LoadInstruction{
		targetReg: targetReg,
		sourceReg: sourceReg,
		targetTy:  targetReg.GetType(),
		sourceTy:  sourceReg.GetType(),
	}
}

// StoreInstruction
//
//	Take sourceTy and sourceValue (literal or reg) and store
//	<a href="https://llvm.org/docs/LangRef.html#store-instruction">source</a>
type StoreInstruction struct {
	sourceTy    LLVMAccessor
	sourceValue Memory
	destReg     Memory
}

func (i StoreInstruction) isInstruction() {}
func (i StoreInstruction) String() string {
	return fmt.Sprintf("store %s %s, %s* %s", i.sourceTy.LLVMInvocation(), i.sourceValue.LLVMInvocation(),
		i.sourceTy.LLVMInvocation(), i.destReg.LLVMInvocation())
}

type AllocaInstruction struct {
	destReg Memory
	destTy  LLVMAccessor
}

func (i AllocaInstruction) isInstruction() {}
func (i AllocaInstruction) String() string {
	return fmt.Sprintf("%s = alloca %s", i.destReg.LLVMInvocation(), i.destTy.LLVMInvocation())
}
func NewAllocaInstruction(destReg Memory) *AllocaInstruction {
	return &AllocaInstruction{
		destReg: destReg,
		destTy:  destReg.GetType(),
	}
}

type ArithmeticInstruction struct {
	operand Operand
	destReg Memory
	ty      LLVMAccessor
	op1     Memory
	op2     Memory
}

func (a ArithmeticInstruction) isInstruction() {}
func (a ArithmeticInstruction) String() string {
	return fmt.Sprintf("%s = %s %s %s, %s %s", a.destReg.LLVMInvocation(), operandName[a.operand],
		a.ty.LLVMInvocation(), a.op1.LLVMInvocation(), a.ty.LLVMInvocation(), a.op2.LLVMInvocation())
}
func NewArithmeticInstruction(binOp internal.BinOp, destinationRegister Memory, operand1 Memory, operand2 Memory) *ArithmeticInstruction {
	var binaryOp Operand
	switch binOp {
	case internal.PLUS:
		binaryOp = Add
	case internal.MINUS:
		binaryOp = Sub
	case internal.MUL:
		binaryOp = Mul
	case internal.DIV:
		binaryOp = Div
	default:
		panic("Not a arithmetic operation")
	}
	return &ArithmeticInstruction{
		operand: binaryOp,
		destReg: destinationRegister,
		ty:      destinationRegister.GetType(),
		op1:     operand1,
		op2:     operand2,
	}
}

type BitcastInstruction struct {
	destReg     Memory
	sourceTy    LLVMAccessor
	sourceValue Memory
	destTy      LLVMAccessor
}

func (i BitcastInstruction) isInstruction() {}
func (i BitcastInstruction) String() string {
	return fmt.Sprintf("%s = bitcast %s %s to %s", i.destReg.LLVMInvocation(),
		i.sourceTy.LLVMInvocation(), i.sourceValue.LLVMInvocation(), i.destTy.LLVMInvocation())
}

type ReturnInstruction struct {
	returnValue Memory
	returnType  LLVMAccessor
}

func (i ReturnInstruction) isInstruction() {}
func (i ReturnInstruction) String() string {
	if i.returnType.LLVMInvocation() == "void" {
		return fmt.Sprintf("ret %s", i.returnType.LLVMInvocation())
	}
	return fmt.Sprintf("ret %s %s", i.returnType.LLVMInvocation(), i.returnValue.LLVMInvocation())
}
func NewReturnInstruction(returnValue Memory) *ReturnInstruction {
	return &ReturnInstruction{
		returnValue: returnValue,
		returnType:  returnValue.GetType(),
	}
}

type FunctionArgumentInstruction struct {
	ty    LLVMAccessor
	value Memory
}

func (i FunctionArgumentInstruction) isInstruction() {}
func (i FunctionArgumentInstruction) String() string {
	return fmt.Sprintf("%s %s", i.ty.LLVMInvocation(), i.value.LLVMInvocation())
}

type CallInstruction struct {
	destReg  Memory
	function *FunctionDeclaration
	args     []*FunctionArgumentInstruction
}

func (i CallInstruction) isInstruction() {}
func (i CallInstruction) String() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("%s = call %s %s(", i.destReg.LLVMDeclaration(),
		i.function.retTy.LLVMInvocation(), i.function.LLVMInvocation()))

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

type GetElementPointerInstruction struct {
	destReg   Memory
	ty        *StructDecl
	ptrSource Memory
	offset    int
}

func (i GetElementPointerInstruction) isInstruction() {}
func (i GetElementPointerInstruction) String() string {
	return fmt.Sprintf("%s = getelementptr %s, %s %s, %s 0, %s %d",
		i.destReg.LLVMDeclaration(), i.ty.LLVMInvocation()[:len(i.ty.LLVMInvocation())-1],
		i.ty.LLVMInvocation(), i.ptrSource.LLVMInvocation(), I32.LLVMInvocation(), I32.LLVMInvocation(), i.offset)
}

type CallScanfInstruction struct {
	destReg Memory
}

func (i CallScanfInstruction) isInstruction() {}
func (i CallScanfInstruction) String() string {
	return fmt.Sprintf("call %s (%s*, ...) %s(%s* getelementptr inbounds ([4 x %s], [4 x %s]* @.read, %s 0, %s 0), %s* %s)",
		I32.LLVMInvocation(), I8.LLVMInvocation(), CSCANF.LLVMInvocation(),
		I8.LLVMInvocation(), I8.LLVMInvocation(), I8.LLVMInvocation(), I32.LLVMInvocation(),
		I32.LLVMInvocation(), I64.LLVMInvocation(), i.destReg.LLVMInvocation(),
	)
}

type CallPrintfInstruction struct {
	fmtString  *StringConstantDeclaration
	paramaters []Memory
}

func (i CallPrintfInstruction) isInstruction() {}
func (i CallPrintfInstruction) String() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("call %s (%s*, ...) %s(%s* getelementptr inbounds ([%d x %s], [%d x %s]* %s, %s 0, %s 0)",
		I32.LLVMInvocation(), I8.LLVMInvocation(), CPRINTF.LLVMInvocation(), I8.LLVMInvocation(), i.fmtString.allignment,
		I32.LLVMInvocation(), i.fmtString.allignment, I32.LLVMInvocation(), i.fmtString.LLVMInvocation(),
		I32.LLVMInvocation(), I32.LLVMInvocation()))
	if len(i.paramaters) > 0 {
		for _, j := range i.paramaters {
			sb.WriteString(fmt.Sprintf(", %s %s", j.GetType().LLVMInvocation(), j.LLVMInvocation()))
		}
	}
	sb.WriteString(")")
	return sb.String()
}

type NotInstruction struct {
	destReg Memory
	ty      LLVMAccessor
	value   Memory
}

func (i NotInstruction) isInstruction() {}
func (i NotInstruction) String() string {
	return fmt.Sprintf("; To be implemented NOT inst")
}

type UnaryBooleanInstruction struct {
	boOp    Operand
	destReg Memory
	ty      LLVMAccessor
	op1     Memory
}

func (i UnaryBooleanInstruction) isInstruction() {}
func (i UnaryBooleanInstruction) String() string {
	var str string
	if i.boOp == Not {
		str = fmt.Sprintf("%s = atomicrmw %s %s* %s, %s* %s 	; Yields NOT in %s. atomicrmw is returns the previous value.",
			i.destReg.LLVMDeclaration(), operandName[i.boOp], i.ty.LLVMInvocation(), i.op1.LLVMInvocation(),
			i.ty.LLVMInvocation(), i.op1.LLVMInvocation(), i.op1.LLVMInvocation())
	} else {
		str = fmt.Sprintf("%s = %s %s %s, %s 1	; Yields the inverse of target",
			i.destReg.LLVMDeclaration(), operandName[Mul], i.op1.GetType().LLVMInvocation(), i.op1.LLVMInvocation(),
			i.op1.GetType().LLVMInvocation())
	}
	return str
}
func NewUnaryBooleanInstruction(boolOp internal.UnOp, destReg Memory, op1 Memory) *UnaryBooleanInstruction {
	var boOp Operand
	switch boolOp {
	case internal.NOT:
		boOp = Not
	case internal.NEG:
		boOp = Neg
	default:
		panic("Not a unary bool op")
	}
	return &UnaryBooleanInstruction{
		boOp:    boOp,
		destReg: destReg,
		ty:      destReg.GetType(),
		op1:     op1,
	}
}
