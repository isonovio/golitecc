package arm

import (
	"fmt"
	"strings"
)

// LoadInstruction
// Loads a 64 bit word into register by taking a starting pointer (op1) and adding a byte offset in memory.
// Use for system memory -> register moves.
type LoadInstruction struct {
	destination Register
	op1         string
	llvmOp1     string
}

func (i *LoadInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewLoadInstruction(destination Register, op1 string) *LoadInstruction {
	return NewLoadInstructionDetailed(destination, op1, op1)
}
func NewLoadInstructionDetailed(destination Register, op1 string, llvmOp1 string) *LoadInstruction {
	op1, llvmOp1 = ConvertLlvmLiteralToArmLiteral(op1, llvmOp1)
	return &LoadInstruction{destination, op1, llvmOp1}
}
func (i *LoadInstruction) ToArm() string {
	return fmt.Sprintf("LDR %s, [%s]\t\t\t@ load %s, %s", i.destination, i.op1, i.destination, i.llvmOp1)
}

// LoadPreIndexedInstruction
// Loads a 64 bit word into register by taking a starting pointer (op1) and adding a byte offset in memory.
// This is useful for structs.
type LoadPreIndexedInstruction struct {
	destination Register
	op1         string
	llvmOp1     string
	byteOffset  string
}

func (i *LoadPreIndexedInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewLoadPreIndexedInstruction(destination Register, op1 string, byteOffset string) *LoadPreIndexedInstruction {
	return NewLoadPreIndexedInstructionDetailed(destination, op1, op1, byteOffset)
}
func NewLoadPreIndexedInstructionDetailed(destination Register, op1 string, llvmOp1 string, byteOffset string) *LoadPreIndexedInstruction {
	op1, byteOffset = ConvertLlvmLiteralToArmLiteral(op1, byteOffset)
	_, llvmOp1 = ConvertLlvmLiteralToArmLiteral("", llvmOp1)
	return &LoadPreIndexedInstruction{destination, op1, llvmOp1, byteOffset}
}
func (i *LoadPreIndexedInstruction) ToArm() string {
	return fmt.Sprintf("LDR %s, [%s, %s]!\t\t\t@ load %s, %s+%s", i.destination, i.op1, i.byteOffset, i.destination, i.llvmOp1, i.byteOffset)
}

// StoreInstruction
// Stores a 64 bit word into register by taking a register and an address in memory.
// Use for register -> system memory moves.
type StoreInstruction struct {
	destination Register
	op1         string
	llvmOp1     string
}

func (i *StoreInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewStoreInstruction(destination Register, op1 string) *StoreInstruction {
	return NewStoreInstructionDetailed(destination, op1, op1)
}
func NewStoreInstructionDetailed(destination Register, op1 string, llvmOp1 string) *StoreInstruction {
	op1, llvmOp1 = ConvertLlvmLiteralToArmLiteral(op1, llvmOp1)
	return &StoreInstruction{destination, op1, llvmOp1}
}
func (i *StoreInstruction) ToArm() string {
	return fmt.Sprintf("STR %s, [%s]\t\t\t@ load %s, %s", i.destination, i.op1, i.destination, i.llvmOp1)
}

// MoveInstruction
// Stores a 64 bit word into register by taking a register and either another register or a string.
// Use for register -> register moves.
type MoveInstruction struct {
	destination Register
	op1         string
	llvmOp1     string
}

func (i *MoveInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewMoveInstruction(destination Register, op1 string) *MoveInstruction {
	return NewMoveInstructionDetailed(destination, op1, op1)
}
func NewMoveInstructionDetailed(destination Register, op1 string, llvmOp1 string) *MoveInstruction {
	op1, llvmOp1 = ConvertLlvmLiteralToArmLiteral(op1, llvmOp1)
	return &MoveInstruction{destination, op1, llvmOp1}
}
func (i *MoveInstruction) ToArm() string {
	return fmt.Sprintf("MOV %s, %s\t\t\t@ mov %s, %s", i.destination, i.op1, i.destination, i.llvmOp1)
}

// AddressPointerInstruction
// Gets the address for the global variable
type AddressPointerInstruction struct {
	destination Register
	global      string
}

func (i *AddressPointerInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewAddressPointerInstruction(destination Register, global string) *AddressPointerInstruction {
	return &AddressPointerInstruction{destination, global}
}
func (i *AddressPointerInstruction) ToArm() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("ADRP %s, %s", i.destination, i.global))
	return sb.String()
}

// PushInstruction
// Stores a 64 bit word onto the stack at the next available offset.
// Use for register -> stack moves.
type PushInstruction struct {
	destination Register
	op1         string
	llvmOp1     string
}

func (i *PushInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewPushInstruction(op1 string, message string) *PushInstruction {
	return &PushInstruction{
		destination: SP,
		op1:         op1,
		llvmOp1:     message,
	}
}
func (i *PushInstruction) ToArm() string {
	return fmt.Sprintf("PUSH %s, %s\t\t\t@ %s", i.destination, i.op1, i.llvmOp1)
}

type StorePairInstruction struct {
	reg1 Register
	reg2 Register
}

func NewStorePairInstruction(reg1 Register, reg2 Register) *StorePairInstruction {
	return &StorePairInstruction{reg1, reg2}
}
func (i *StorePairInstruction) String() string {
	return string("StorePairInstruction(" + i.reg1 + " " + i.reg2 + ")")
}
func (i *StorePairInstruction) ToArm() string {
	return fmt.Sprintf("STP %s, %s [%s]", i.reg1, i.reg2, SP)
}

type LoadPairInstruction struct {
	reg1 Register
	reg2 Register
}

func NewLoadPairInstruction(reg1 Register, reg2 Register) *LoadPairInstruction {
	return &LoadPairInstruction{reg1, reg2}
}
func (i *LoadPairInstruction) String() string {
	return string("LoadPairInstruction(" + i.reg1 + " " + i.reg2 + ")")
}
func (i *LoadPairInstruction) ToArm() string {
	return fmt.Sprintf("LDP %s, %s, [%s], #16", i.reg1, i.reg2, SP)
}
