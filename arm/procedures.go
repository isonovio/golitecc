package arm

// import (
// 	"fmt"
// 	"strings"
// )

// // CMallocProcedureInstruction
// // Will produce a malloc of the size in bytes asked for in register X0 before moving to destination
// type CMallocProcedureInstruction struct {
// 	numberOfBytes int
// 	destination   Register

// 	ty string

// 	prepMallocMove *MoveInstruction
// 	postMallocMove *MoveInstruction
// }

// func (i *CMallocProcedureInstruction) String() string {
// 	return "CMallocProcedureInstruction"
// }

// func NewCMallocProcedureInstruction(destination Register, numberOfBytes int, ty string) *CMallocProcedureInstruction {
// 	return &CMallocProcedureInstruction{
// 		numberOfBytes:  numberOfBytes,
// 		destination:    destination,
// 		prepMallocMove: NewMoveInstruction(X0, string(rune(numberOfBytes))),
// 		postMallocMove: NewMoveInstruction(destination, destination.String()),
// 	}
// }
// func (i *CMallocProcedureInstruction) ToArm() string {
// 	sb := strings.Builder{}
// 	sb.WriteString(fmt.Sprintf("@ Mallocing %s bytes for %s\n", i.numberOfBytes, i.ty))
// 	sb.WriteString(i.prepMallocMove.ToArm() + "\n")
// 	sb.WriteString("\tbl malloc\t\t\t@ Uses the number of bytes stored in X0 as target size\n")
// 	sb.WriteString(i.postMallocMove.ToArm() + "\n")
// 	return sb.String()
// }

// type CFreeProcedureInstruction struct {
// 	source       Register
// 	prepFreeMove *MoveInstruction
// }

// func (i *CFreeProcedureInstruction) String() string {
// 	return "CFreeProcedureInstruction"
// }

// func NewCFreeProcedureInstruction(register Register) *CFreeProcedureInstruction {
// 	return &CFreeProcedureInstruction{
// 		source:       register,
// 		prepFreeMove: NewMoveInstruction(X0, register.ToArm()),
// 	}
// }
// func (i *CFreeProcedureInstruction) ToArm() string {
// 	sb := strings.Builder{}
// 	sb.WriteString(i.prepFreeMove.ToArm() + "\n")
// 	sb.WriteString("\tbl free\n")
// 	return sb.String()
// }

// type CPrintfProcedureInstruction struct {
// 	sstr        *StaticStr
// 	destination Register

// 	adrpString         *AddressPointerInstruction
// 	adrpAdd            *AddInstruction
// 	adrpParamaterMoves []Instruction
// }

// func (i *CPrintfProcedureInstruction) ToArm() string {
// 	sb := strings.Builder{}
// 	sb.WriteString(i.adrpString.String() + "\n")
// 	sb.WriteString("\t" + i.adrpAdd.ToArm() + "\n")
// 	for _, instr := range i.adrpParamaterMoves {
// 		sb.WriteString("\t" + instr.ToArm() + "\n")
// 	}
// 	return sb.String()
// }

// func NewCPrintfProcedureInstruction(sstr *StaticStr, parameters ...Register) *CPrintfProcedureInstruction {
// 	return NewCPrintfProcedureInstructionLoadNonStandard(sstr, X0, parameters...)
// }
// func NewCPrintfProcedureInstructionLoadNonStandard(sstr *StaticStr, source Register, parameters ...Register) *CPrintfProcedureInstruction {
// 	var moves []Instruction = make([]Instruction, 0)
// 	if source != X0 {
// 		moves = append(moves, NewMoveInstruction(source, X0))
// 	}
// 	for i, src_reg := range parameters {
// 		if i < 9 {
// 			moves = append(moves, NewMoveInstruction(IntToRegister(i+1), src_reg.ToArm()))
// 		} else {
// 			moves = append(moves, NewPushInstruction(SP, src_reg.ToArm()))
// 		}
// 	}

// 	return &CPrintfProcedureInstruction{
// 		sstr:               sstr,
// 		adrpString:         NewAddressPointerInstruction(source, sstr.callName),
// 		adrpAdd:            NewAddInstruction(source, source.ToArm(), sstr.LoadOffset(12), "", false),
// 		adrpParamaterMoves: moves,
// 	}
// }
// func (i *CPrintfProcedureInstruction) String() string {
// 	return "CPrintfProcedureInstruction(" + i.sstr.String() + ", ...)"
// }

// type CReadfProcedureInstruction struct {
// 	sstr        *StaticStr
// 	destination Register

// 	adrpString  *AddressPointerInstruction
// 	adrpAddPrep *AddInstruction
// 	adrpAddPost *AddInstruction
// }

// // NewCReadfProcedureInstruction
// // Storage Address is the place to place the value.  It's either a raw register, or the SP with a non-zero offset.
// func NewCReadfProcedureInstruction(storageAddress Register, offset string, readString *StaticStr) *CReadfProcedureInstruction {
// 	return &CReadfProcedureInstruction{
// 		sstr:        readString,
// 		destination: storageAddress,
// 		adrpString:  NewAddressPointerInstruction(X0, readString.callName),
// 		adrpAddPrep: NewAddInstruction(X0, X0, readString.LoadOffset(12), "", false),
// 		adrpAddPost: NewAddInstruction(X1, storageAddress.ToArm(), offset, "", false),
// 	}
// }
// func (i *CReadfProcedureInstruction) ToArm() string {
// 	sb := strings.Builder{}
// 	sb.WriteString("\t" + i.adrpString.ToArm() + "\n")
// 	sb.WriteString("\t" + i.adrpAddPrep.ToArm() + "\n")
// 	sb.WriteString("\t" + i.adrpAddPost.ToArm() + "\n")
// 	return sb.String()
// }
// func (i *CReadfProcedureInstruction) String() string {
// 	return "CReadfProcedureInstruction"
// }

// // IfElseProcedureInstruction
// // If / Else procedure store
// type IfElseProcedureInstruction struct {
// 	conditionInstructions []Instruction
// 	thenInstructions      []Instruction
// 	elseInstructions      []Instruction
// 	thenLabel             string
// 	elseLabel             string
// }

// // IfProcedureInstruction
// // If / Else procedure store
// type IfProcedureInstruction struct {
// 	conditionInstructions []Instruction
// 	thenInstructions      []Instruction
// 	slipLabel             string
// }
