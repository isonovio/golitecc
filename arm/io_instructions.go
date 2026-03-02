package arm

import "fmt"

// LoadInstruction
// Loads a 64 bit word into register by taking a starting pointer (op1) and adding a byte offset in memory.
// Use for system memory -> register moves.
type LoadInstruction struct {
	destination Register
	op1         string
	llvmOp1     string
}

func NewLoadInstruction(destination Register, op1 string) *LoadInstruction {
	return NewLoadInstructionDetailed(destination, op1, op1)
}
func NewLoadInstructionDetailed(destination Register, op1 string, llvmOp1 string) *LoadInstruction {
	op1, llvmOp1 = ConvertLlvmLiteralToArmLiteral(op1, llvmOp1)
	return &LoadInstruction{destination, op1, llvmOp1}
}
func (i *LoadInstruction) String() string {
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

func NewLoadPreIndexedInstruction(destination Register, op1 string, byteOffset string) *LoadPreIndexedInstruction {
	return NewLoadPreIndexedInstructionDetailed(destination, op1, op1, byteOffset)
}
func NewLoadPreIndexedInstructionDetailed(destination Register, op1 string, llvmOp1 string, byteOffset string) *LoadPreIndexedInstruction {
	op1, byteOffset = ConvertLlvmLiteralToArmLiteral(op1, byteOffset)
	_, llvmOp1 = ConvertLlvmLiteralToArmLiteral("", llvmOp1)
	return &LoadPreIndexedInstruction{destination, op1, llvmOp1, byteOffset}
}
func (i *LoadPreIndexedInstruction) String() string {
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

func NewStoreInstruction(destination Register, op1 string) *StoreInstruction {
	return NewStoreInstructionDetailed(destination, op1, op1)
}
func NewStoreInstructionDetailed(destination Register, op1 string, llvmOp1 string) *StoreInstruction {
	op1, llvmOp1 = ConvertLlvmLiteralToArmLiteral(op1, llvmOp1)
	return &StoreInstruction{destination, op1, llvmOp1}
}
func (i *StoreInstruction) String() string {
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

func NewMoveInstructionInstruction(destination Register, op1 string) *MoveInstruction {
	return NewMoveInstructionDetailed(destination, op1, op1)
}
func NewMoveInstructionDetailed(destination Register, op1 string, llvmOp1 string) *MoveInstruction {
	op1, llvmOp1 = ConvertLlvmLiteralToArmLiteral(op1, llvmOp1)
	return &MoveInstruction{destination, op1, llvmOp1}
}
func (i *MoveInstruction) String() string {
	return fmt.Sprintf("MOV %s, %s\t\t\t@ mov %s, %s", i.destination, i.op1, i.destination, i.llvmOp1)
}
