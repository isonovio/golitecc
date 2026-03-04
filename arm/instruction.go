package arm

type Instruction interface {
	String() string
	ToArm() string
}

func ConvertLlvmLiteralToArmLiteral(op1 string, op2 string) (string, string) {
	if !IsRegister(op1) {
		op1 = "#" + op1
	}
	if !IsRegister(op2) {
		op2 = "#" + op2
	}
	return op1, op2
}
