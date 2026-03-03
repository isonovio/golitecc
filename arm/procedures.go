package arm

import (
	"fmt"
	"strings"
)

// CMallocProcedureInstruction
// Will produce a malloc of the size in bytes asked for in register X0 before moving to destination
type CMallocProcedureInstruction struct {
	numberOfBytes int
	destination   Register

	ty string

	prepMallocMove *MoveInstruction
	postMallocMove *MoveInstruction
}

func (i *CMallocProcedureInstruction) String() string {
	return "CMallocProcedureInstruction"
}

func NewCMallocProcedureInstruction(destination Register, numberOfBytes int, ty string) *CMallocProcedureInstruction {
	return &CMallocProcedureInstruction{
		numberOfBytes:  numberOfBytes,
		destination:    destination,
		prepMallocMove: NewMoveInstruction(X0, string(rune(numberOfBytes))),
		postMallocMove: NewMoveInstruction(destination, destination.String()),
	}
}
func (i *CMallocProcedureInstruction) ToArm() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("@ Mallocing %s bytes for %s\n", i.numberOfBytes, i.ty))
	sb.WriteString(i.prepMallocMove.String() + "\n")
	sb.WriteString("\tbl malloc\t\t\t@ Uses the number of bytes stored in X0 as target size\n")
	sb.WriteString(i.postMallocMove.String() + "\n")
	return sb.String()
}

type CFreeProcedureInstruction struct {
	source       Register
	prepFreeMove *MoveInstruction
}

func (i *CFreeProcedureInstruction) String() string {
	return "CFreeProcedureInstruction"
}

func NewCFreeProcedureInstruction(register Register) *CFreeProcedureInstruction {
	return &CFreeProcedureInstruction{
		source:       register,
		prepFreeMove: NewMoveInstruction(X0, register.String()),
	}
}
func (i *CFreeProcedureInstruction) ToArm() string {
	sb := strings.Builder{}
	sb.WriteString(i.prepFreeMove.String() + "\n")
	sb.WriteString("\tbl free\n")
	return sb.String()
}

type CPrintfProcedureInstruction struct {
	sstr        *StaticString
	destination Register

	adrpString         *AddressPointerInstruction
	adrpAdd            *AddInstruction
	adrpParamaterMoves []Instruction
}

func (i *CPrintfProcedureInstruction) ToArm() string {
	sb := strings.Builder{}
	sb.WriteString(i.adrpString.String() + "\n")
	sb.WriteString("\t" + i.adrpAdd.String() + "\n")
	for _, instr := range i.adrpParamaterMoves {
		sb.WriteString("\t" + instr.String() + "\n")
	}
	return sb.String()
}

func NewCPrintfProcedureInstruction(sstr *StaticString, parameters ...Register) *CPrintfProcedureInstruction {
	return NewCPrintfProcedureInstructionLoadNonStandard(sstr, X0, parameters...)
}
func NewCPrintfProcedureInstructionLoadNonStandard(sstr *StaticString, source Register, parameters ...Register) *CPrintfProcedureInstruction {
	var moves []Instruction = make([]Instruction, 0)
	if source != X0 {
		moves = append(moves, NewMoveInstruction(source, X0))
	}
	for i, src_reg := range parameters {
		if i < 9 {
			moves = append(moves, NewMoveInstruction(IntToRegister(i+1), src_reg.String()))
		} else {
			moves = append(moves, NewPushInstruction(SP, src_reg.String()))
		}
	}

	return &CPrintfProcedureInstruction{
		sstr:               sstr,
		adrpString:         NewAddressPointerInstruction(source, sstr.callName),
		adrpAdd:            NewAddInstruction(source, source.String(), fmt.Sprintf(":lo12:%s", sstr.callName), false),
		adrpParamaterMoves: moves,
	}
}
func (i *CPrintfProcedureInstruction) String() string {
	return "CPrintfProcedureInstruction(" + i.sstr.String() + ", ...)"
}
