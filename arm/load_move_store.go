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
	comment     string
}

func (i *LoadInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewLoadInstruction(destination Register, op1 string) *LoadInstruction {
	return NewLoadInstructionDetailed(destination, op1, "")
}
func NewLoadInstructionDetailed(destination Register, op1 string, comment string) *LoadInstruction {
	op1, _ = ConvertLlvmLiteralToArmLiteral(op1, op1)
	return &LoadInstruction{destination, op1, comment}
}
func (i *LoadInstruction) ToArm() string {
	return fmt.Sprintf("LDR %s, [%s]\t\t\t@ %s", i.destination, i.op1, i.comment)
}

// LoadPreIndexedInstruction
// Loads a 64 bit word into register by taking a starting pointer (op1) and adding a byte offset in memory.
// This is useful for structs.
type LoadPreIndexedInstruction struct {
	destination Register
	op1         string
	comment     string
	byteOffset  string
}

func (i *LoadPreIndexedInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewLoadPreIndexedInstruction(destination Register, op1 string, byteOffset string) *LoadPreIndexedInstruction {
	return NewLoadPreIndexedInstructionDetailed(destination, op1, "", byteOffset)
}
func NewLoadPreIndexedInstructionDetailed(destination Register, op1 string, comment string, byteOffset string) *LoadPreIndexedInstruction {
	op1, byteOffset = ConvertLlvmLiteralToArmLiteral(op1, byteOffset)
	return &LoadPreIndexedInstruction{destination, op1, comment, byteOffset}
}
func (i *LoadPreIndexedInstruction) ToArm() string {
	return fmt.Sprintf("LDR %s, [%s, %s]!\t\t\t@ %s", i.destination, i.op1, i.byteOffset, i.comment)
}

// StoreInstruction
// Stores a 64 bit word into register by taking a register and an address in memory.
// Use for register -> system memory moves.
type StoreInstruction struct {
	destination Register
	op1         string
	comment     string
}

func (i *StoreInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewStoreInstruction(destination Register, op1 string) *StoreInstruction {
	return NewStoreInstructionDetailed(destination, op1, "")
}
func NewStoreInstructionDetailed(destination Register, op1 string, comment string) *StoreInstruction {
	op1, _ = ConvertLlvmLiteralToArmLiteral(op1, "")
	return &StoreInstruction{destination, op1, comment}
}
func (i *StoreInstruction) ToArm() string {
	return fmt.Sprintf("STR %s, [%s]\t\t\t@ %s", i.destination, i.op1, i.comment)
}

// MoveInstruction
// Stores a 64 bit word into register by taking a register and either another register or a string.
// Use for register -> register moves.
type MoveInstruction struct {
	destination Register
	op1         string
	comment     string
}

func (i *MoveInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewMoveInstruction(destination Register, op1 string) *MoveInstruction {
	return NewMoveInstructionDetailed(destination, op1, "")
}
func NewMoveInstructionDetailed(destination Register, op1 string, comment string) *MoveInstruction {
	op1, _ = ConvertLlvmLiteralToArmLiteral(op1, "")
	return &MoveInstruction{destination, op1, comment}
}
func (i *MoveInstruction) ToArm() string {
	return fmt.Sprintf("MOV %s, %s\t\t\t@ %s", i.destination, i.op1, i.comment)
}

// AddressPointerInstruction
// Gets the address for the global variable
type AddressPointerInstruction struct {
	destination Register
	global      string
	comment     string
}

func (i *AddressPointerInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewAddressPointerInstruction(destination Register, global string) *AddressPointerInstruction {
	return NewAddressPointerInstructionDetailed(destination, global, "")
}
func NewAddressPointerInstructionDetailed(destination Register, global string, comment string) *AddressPointerInstruction {
	return &AddressPointerInstruction{destination, global, comment}
}
func (i *AddressPointerInstruction) ToArm() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("ADRP %s, %s\t\t\t@ %s", i.destination, i.global, i.comment))
	return sb.String()
}

// PushInstruction
// Stores a 64 bit word onto the stack at the next available offset.
// Use for register -> stack moves.
type PushInstruction struct {
	destination Register
	op1         string
	comment     string
}

func (i *PushInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewPushInstruction(op1 string, message string) *PushInstruction {
	return &PushInstruction{
		destination: SP,
		op1:         op1,
		comment:     message,
	}
}
func (i *PushInstruction) ToArm() string {
	return fmt.Sprintf("PUSH %s, %s\t\t\t@ %s", i.destination, i.op1, i.comment)
}

type StorePairInstruction struct {
	reg1    Register
	reg2    Register
	comment string
}

func NewStorePairInstruction(reg1 Register, reg2 Register, comment string) *StorePairInstruction {
	return &StorePairInstruction{reg1, reg2, comment}
}
func (i *StorePairInstruction) String() string {
	return string("StorePairInstruction(" + i.reg1 + " " + i.reg2 + ")")
}
func (i *StorePairInstruction) ToArm() string {
	return fmt.Sprintf("STP %s, %s [%s]\t\t\t@ %s",
		i.reg1,
		i.reg2,
		SP,
		i.comment)
}

type LoadPairInstruction struct {
	reg1    Register
	reg2    Register
	comment string
}

func NewLoadPairInstruction(reg1 Register, reg2 Register, comment string) *LoadPairInstruction {
	return &LoadPairInstruction{reg1, reg2, comment}
}
func (i *LoadPairInstruction) String() string {
	return string("LoadPairInstruction(" + i.reg1 + " " + i.reg2 + ")")
}
func (i *LoadPairInstruction) ToArm() string {
	return fmt.Sprintf("LDP %s, %s, [%s], #16\t\t\t@ %s", i.reg1, i.reg2, SP, i.comment)
}
