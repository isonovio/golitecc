package arm

import "strings"

type Instruction interface {
	String() string
	ToArm() string
}

// ConvertLlvmLiteralToArmLiteral
// Checks if it is a register, or a literal.  Assumes its has been put into Register or literal form.
func ConvertLlvmLiteralToArmLiteral(op1 string, op2 string) (string, string) {
	if !IsRegister(op1) {
		op1 = "#" + op1
	}
	if !IsRegister(op2) {
		op2 = "#" + op2
	}
	return op1, op2
}

func ConvertLlvmLiterals(op1 string, op2 string) (string, string) {
	if !StartsWithPrecent(op1) {
		op1 = "#" + op1
	}
	if !StartsWithPrecent(op2) {
		op2 = "#" + op2
	}
	return op1, op2
}

func StartsWithPrecent(op1 string) bool {
	return strings.HasPrefix(op1, "%")
}
