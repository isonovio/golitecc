package arm

import (
	"fmt"
)

// Arithmetic Instructions
// [Reference](./resources/DDI0403E_e_armv7m_arm.pdf#107)

// AddInstruction
// Produces an ARM9-A ADD instruction (pg107)
type AddInstruction struct {
	destination Register
	op1         string
	op2         string
	llvmOp1     string
	llvmOp2     string
	comparison  bool
}

func (i *AddInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewAddInstruction(destination Register, op1 string, op2 string, comparison bool) *AddInstruction {
	return NewAddInstructionDetailed(destination, op1, op2, op1, op2, comparison)
}
func NewAddInstructionDetailed(destination Register, op1 string, op2 string, llvmOp1 string, llvmOp2 string, comparison bool) *AddInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	llvmOp1, llvmOp2 = ConvertLlvmLiteralToArmLiteral(llvmOp1, llvmOp2)
	return &AddInstruction{destination, op1, op2, llvmOp1, llvmOp2, comparison}
}
func (i *AddInstruction) ToArm() string {
	var s string = ""
	if i.comparison {
		s = "S"
	}
	return fmt.Sprintf("ADD%s %s, %s, %s\t\t\t@ %s = %s + %s", s, i.destination, i.op1,
		i.op2, i.destination, i.op1, i.op2)
}

// SubInstruction
// Produces an ARM9-A SUB instruction (pg107)
type SubInstruction struct {
	destination Register
	op1         string
	op2         string
	llvmOp1     string
	llvmOp2     string
	comparison  bool
}

func (i *SubInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewSubInstruction(destination Register, op1 string, op2 string, comparison bool) *SubInstruction {
	return NewSubInstructionDetailed(destination, op1, op2, op1, op2, comparison)
}
func NewSubInstructionDetailed(destination Register, op1 string, op2 string, llvmOp1 string, llvmOp2 string, comparison bool) *SubInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	llvmOp1, llvmOp2 = ConvertLlvmLiteralToArmLiteral(llvmOp1, llvmOp2)
	return &SubInstruction{destination, op1, op2, llvmOp1, llvmOp2, comparison}
}
func (i *SubInstruction) ToArm() string {
	var s string = ""
	if i.comparison {
		s = "S"
	}
	return fmt.Sprintf("SUB%s %s, %s, %s\t\t\t@ %s = %s - %s", s, i.destination, i.op1,
		i.op2, i.destination, i.op1, i.op2)
}

// MulInstruction
// Produces an ARM9-A MUL instruction (pg109/302)
// 64 = 64 * 64
type MulInstruction struct {
	destination Register
	op1         string
	op2         string
	llvmOp1     string
	llvmOp2     string
}

func (i *MulInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewMulInstruction(destination Register, op1 string, op2 string) *MulInstruction {
	return NewMulInstructionDetailed(destination, op1, op2, op1, op2)
}
func NewMulInstructionDetailed(destination Register, op1 string, op2 string, llvmOp1 string, llvmOp2 string) *MulInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	llvmOp1, llvmOp2 = ConvertLlvmLiteralToArmLiteral(llvmOp1, llvmOp2)
	return &MulInstruction{destination, op1, op2, llvmOp1, llvmOp2}
}
func (i *MulInstruction) ToArm() string {
	return fmt.Sprintf("MUL %s, %s, %s\t\t\t@ %s = %s * %s", i.destination, i.op1,
		i.op2, i.destination, i.op1, i.op2)
}

// SMAddLInstruction
// Produces an ARM9-A MLA (Multiply-Add) instruction (pg109/289)
// 64 = 32 * 32 + 64
type SMAddLInstruction struct {
	destination Register
	op1         string
	op2         string
	op3         string
	llvmOp1     string
	llvmOp2     string
	llvmOp3     string
}

func (i *SMAddLInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewSMAddLInstruction(destination Register, op1 string, op2 string, op3 string) *SMAddLInstruction {
	return NewSMAddLInstructionDetailed(destination, op1, op2, op3, op1, op2, op3)
}
func NewSMAddLInstructionDetailed(destination Register, op1 string, op2 string, op3 string, llvmOp1 string,
	llvmOp2 string, llvmOp3 string) *SMAddLInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	llvmOp1, llvmOp2 = ConvertLlvmLiteralToArmLiteral(llvmOp1, llvmOp2)
	op3, llvmOp3 = ConvertLlvmLiteralToArmLiteral(op3, llvmOp3)
	return &SMAddLInstruction{destination, op1, op2, op3, llvmOp1, llvmOp2, llvmOp3}
}
func (i *SMAddLInstruction) ToArm() string {
	return fmt.Sprintf("SMADDL %s, %s, %s, %s\t\t\t@ %s = (%s * %s) + %s", i.destination, i.op1,
		i.op2, i.op3, i.destination, i.llvmOp1, i.llvmOp2, i.llvmOp3)
}

// ReduceToMultiplyAdd
// Converts Multiply and Add to an MLA.
// Uses both i1.op1, i1.op2, and i2.op2.
func ReduceToMultiplyAdd(i1 MulInstruction, i2 AddInstruction, destination Register) *SMAddLInstruction {
	return &SMAddLInstruction{
		destination: destination,
		op1:         i1.op1,
		op2:         i1.op2,
		op3:         i2.op2,
		llvmOp1:     i1.llvmOp1,
		llvmOp2:     i1.llvmOp2,
		llvmOp3:     i2.llvmOp2,
	}
}

// SMSubLInstruction
// Produces an ARM9-A MLS (Multiply-Sub) instruction (pg109/290)
// 64 = 32 * 32 - 64
type SMSubLInstruction struct {
	destination Register
	op1         string
	op2         string
	op3         string
	llvmOp1     string
	llvmOp2     string
	llvmOp3     string
}

func (i *SMSubLInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewSMSubLInstruction(destination Register, op1 string, op2 string, op3 string) *SMSubLInstruction {
	return NewSMSubLInstructionDetailed(destination, op1, op2, op3, op1, op2, op3)
}
func NewSMSubLInstructionDetailed(destination Register, op1 string, op2 string, op3 string, llvmOp1 string,
	llvmOp2 string, llvmOp3 string) *SMSubLInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	llvmOp1, llvmOp2 = ConvertLlvmLiteralToArmLiteral(llvmOp1, llvmOp2)
	op3, llvmOp3 = ConvertLlvmLiteralToArmLiteral(op3, llvmOp3)
	return &SMSubLInstruction{destination, op1, op2, op3, llvmOp1, llvmOp2, llvmOp3}
}
func (i *SMSubLInstruction) ToArm() string {
	return fmt.Sprintf("SMSUBL %s, %s, %s, %s\t\t\t@ %s = (%s * %s) - %s", i.destination, i.op1,
		i.op2, i.op3, i.destination, i.llvmOp1, i.llvmOp2, i.llvmOp3)
}

// ReduceToMultiplySub
// Converts Multiply and Add to an MLA.
// Uses both i1.op1, i1.op2, and i2.op2.
func ReduceToMultiplySub(i1 MulInstruction, i2 SubInstruction, destination Register) *SMSubLInstruction {
	return &SMSubLInstruction{
		destination: destination,
		op1:         i1.op1,
		op2:         i1.op2,
		op3:         i2.op2,
		llvmOp1:     i1.llvmOp1,
		llvmOp2:     i1.llvmOp2,
		llvmOp3:     i2.llvmOp2,
	}
}

// DivInstruction
// Produces an ARM9-A DIV instruction (pg109/302)
// 64 = 64 * 64
type DivInstruction struct {
	destination Register
	op1         string
	op2         string
	llvmOp1     string
	llvmOp2     string
}

func (i *DivInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewDivInstruction(destination Register, op1 string, op2 string) *DivInstruction {
	return NewDivInstructionDetailed(destination, op1, op2, op1, op2)
}
func NewDivInstructionDetailed(destination Register, op1 string, op2 string, llvmOp1 string, llvmOp2 string) *DivInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	llvmOp1, llvmOp2 = ConvertLlvmLiteralToArmLiteral(llvmOp1, llvmOp2)
	return &DivInstruction{destination, op1, op2, llvmOp1, llvmOp2}
}
func (i *DivInstruction) ToArm() string {
	return fmt.Sprintf("SDIV %s, %s, %s\t\t\t@ %s = %s / %s", i.destination, i.op1,
		i.op2, i.destination, i.op1, i.op2)
}

// BinaryInstruction
//	Add a binary based instruction
type BinaryInstruction struct {
	destination Register
	op1         string
	op2         string
	op          string
}

func NewBinaryInstruction(destination Register, op1, op2, op string) *BinaryInstruction {
	return &BinaryInstruction{destination: destination, op1: op1, op2: op2, op: op}
}
func (i *BinaryInstruction) String() string {
	panic("implement me")
}
func (i *BinaryInstruction) ToArm() string {
	var instruction string
	switch i.op {
	case "and":
		instruction = "AND"
	case "or":
		instruction = "ORR"
	case "nor":
		instruction = "ORN"
	case "xnor":
		instruction = "EON"
	case "xor":
		instruction = "EOR"
	default:
		instruction = "NOP"
	}
	return fmt.Sprintf("%s %s, %s, %s",
		instruction, i.destination.ToArm(), i.op2, i.op1)
}
