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
	comment     string
	comparison  bool
}

func (i *AddInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewAddInstruction(destination Register, op1 string, op2 string, comment string, comparison bool) *AddInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	return &AddInstruction{destination, op1, op2, comment, comparison}
}
func (i *AddInstruction) ToArm() string {
	var s string = ""
	if i.comparison {
		s = "S"
	}
	return fmt.Sprintf("ADD%s %s, %s, %s\t\t\t@ %s", s, i.destination, i.op1,
		i.op2, i.comment)
}

// SubInstruction
// Produces an ARM9-A SUB instruction (pg107)
type SubInstruction struct {
	destination Register
	op1         string
	op2         string
	comment     string
	comparison  bool
}

func (i *SubInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewSubInstruction(destination Register, op1 string, op2 string, comment string, comparison bool) *SubInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	return &SubInstruction{destination, op1, op2, comment, comparison}
}
func (i *SubInstruction) ToArm() string {
	var s string = ""
	if i.comparison {
		s = "S"
	}
	return fmt.Sprintf("SUB%s %s, %s, %s\t\t\t@ %s", s, i.destination, i.op1,
		i.op2, i.comment)
}

// MulInstruction
// Produces an ARM9-A MUL instruction (pg109/302)
// 64 = 64 * 64
type MulInstruction struct {
	destination Register
	op1         string
	op2         string
	comment     string
}

func (i *MulInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewMulInstruction(destination Register, op1 string, op2 string, comment string) *MulInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	return &MulInstruction{destination, op1, op2, comment}
}
func (i *MulInstruction) ToArm() string {
	return fmt.Sprintf("MUL %s, %s, %s\t\t\t@ %s", i.destination, i.op1,
		i.op2, i.comment)
}

// SMAddLInstruction
// Produces an ARM9-A MLA (Multiply-Add) instruction (pg109/289)
// 64 = 32 * 32 + 64
type SMAddLInstruction struct {
	destination Register
	op1         string
	op2         string
	op3         string
	comment     string
}

func (i *SMAddLInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewSMAddLInstruction(destination Register, op1 string, op2 string, op3 string, comment string) *SMAddLInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	op3, _ = ConvertLlvmLiteralToArmLiteral(op3, "")
	return &SMAddLInstruction{destination, op1, op2, op3, comment}
}
func (i *SMAddLInstruction) ToArm() string {
	return fmt.Sprintf("SMADDL %s, %s, %s, %s\t\t\t@ %s", i.destination, i.op1,
		i.op2, i.op3, i.comment)
}

// ReduceToMultiplyAdd
// Converts Multiply and Add to an MLA.
// Uses both i1.op1, i1.op2, and i2.op2.
func ReduceToMultiplyAdd(i1 MulInstruction, i2 AddInstruction, destination Register, comment string) *SMAddLInstruction {
	return &SMAddLInstruction{
		destination: destination,
		op1:         i1.op1,
		op2:         i1.op2,
		op3:         i2.op2,
		comment:     comment,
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
	comment     string
}

func (i *SMSubLInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewSMSubLInstruction(destination Register, op1 string, op2 string, op3 string, comment string) *SMSubLInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	op3, _ = ConvertLlvmLiteralToArmLiteral(op3, "")
	return &SMSubLInstruction{destination, op1, op2, op3, comment}
}
func (i *SMSubLInstruction) ToArm() string {
	return fmt.Sprintf("SMSUBL %s, %s, %s, %s\t\t\t@ %s", i.destination, i.op1,
		i.op2, i.op3, i.comment)
}

// ReduceToMultiplySub
// Converts Multiply and Add to an MLA.
// Uses both i1.op1, i1.op2, and i2.op2.
func ReduceToMultiplySub(i1 MulInstruction, i2 SubInstruction, destination Register, comment string) *SMSubLInstruction {
	return &SMSubLInstruction{
		destination: destination,
		op1:         i1.op1,
		op2:         i1.op2,
		op3:         i2.op2,
		comment:     comment,
	}
}

// DivInstruction
// Produces an ARM9-A DIV instruction (pg109/302)
// 64 = 64 * 64
type DivInstruction struct {
	destination Register
	op1         string
	op2         string
	comment     string
}

func (i *DivInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewDivInstruction(destination Register, op1 string, op2 string, comment string) *DivInstruction {
	op1, op2 = ConvertLlvmLiteralToArmLiteral(op1, op2)
	return &DivInstruction{destination, op1, op2, comment}
}
func (i *DivInstruction) ToArm() string {
	return fmt.Sprintf("SDIV %s, %s, %s\t\t\t@ %s", i.destination, i.op1,
		i.op2, i.comment)
}

// BinaryInstruction
//
//	Add a binary based instruction
type BinaryInstruction struct {
	destination Register
	op1         string
	op2         string
	op          string
	comment     string
}

func NewBinaryInstruction(destination Register, op1, op2, op string, comment string) *BinaryInstruction {
	return &BinaryInstruction{destination: destination, op1: op1,
		op2: op2, op: op, comment: comment}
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
	return fmt.Sprintf("%s %s, %s, %s\t\t\t@ %s",
		instruction, i.destination.ToArm(), i.op2, i.op1, i.comment)
}
