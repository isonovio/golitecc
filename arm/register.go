package arm

import "strings"

// Register AArch64 Registers
//
//	 _______________________________________________________
//	| X0 | General        | W0     |                       |
//	| X1 | purpose        | W1     |                       |
//	| X2 | registers      | W2     |                       |
//	| X3 | used for       | W3     |                       |
//	| X4 | passing        | W4     |                       |
//	| X5 | arguments      | W5     |                       |
//	| X6 | and return     | W6     |                       |
//	| X7 | values         | W7     |                       |
//	|____|________________|________|_______________________|
//	| X8 | Syscall number | W8     |                       |
//	|____|________________|________|_______________________|
//	| X9 |                | W9     |                       |
//	| X10|                | W10    |                       |
//	| X11|                | W11    |                       |
//	| X12|                | W12    |                       |
//	| X13|                | W13    |                       |
//	| X14|                | W14    |                       |
//	| X15|                | W15    |                       |
//	|____|________________|________|_______________________|
//	| X16| Temporary      | W16    |                       |
//	| X17| registers      | W17    |                       |
//	|____|________________|________|_______________________|
//	| X18| Platform       | W18    |                       |
//	|    | register       |        |                       |
//	|____|________________|________|_______________________|
//	| X19|                | W19    |                       |
//	| X20|                | W20    |                       |
//	| X21|                | W21    |                       |
//	| X22|                | W22    |                       |
//	| X23| Callee-saved   | W23    |                       |
//	| X24| registers      | W24    |                       |
//	| X25|                | W25    |                       |
//	| X26|                | W26    |                       |
//	| X27|                | W27    |                       |
//	| X28|                | W28    |                       |
//	|____|________________|________|_______________________|
//	| X29| Frame pointer  | W29    |                       |
//	|____|________________|________|_______________________|
//	| X30| Link register  | W30    |                       |
//	|____|________________|________|_______________________|
//	| SP | Stack pointer  |        |                       |
//	|____|________________|________|_______________________|
//	| PC | Program        |        |                       |
//	|    | counter        |        |                       |
//	|____|________________|________|_______________________|
//	| PSTATE | Processor State Register                   |
//	|_____________________________________________________|
type Register string

func (r Register) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func IntToRegister(i int) Register {
	switch i {
	case 0:
		return X0
	case 1:
		return X1
	case 2:
		return X2
	case 3:
		return X3
	case 4:
		return X4
	case 5:
		return X5
	case 6:
		return X6
	case 7:
		return X7
	case 8:
		return X8
	case 9:
		return X9
	case 10:
		return X10
	case 11:
		return X11
	case 12:
		return X12
	case 13:
		return X13
	case 14:
		return X14
	case 15:
		return X15
	case 16:
		return X16
	case 17:
		return X17
	case 18:
		return X18
	case 19:
		return X19
	case 20:
		return X20
	case 21:
		return X21
	case 22:
		return X22
	case 23:

		return X23
	case 24:
		return X24
	case 25:
		return X25
	case 26:
		return X26
	case 27:
		return X27
	case 28:
		return X28
	case 29:
		return X29
	case 30:
		return X30
	default:
		return XZR
	}
}

const (
	// XZR 64 bit Global '0'; ignore writes.  https://developer.arm.com/documentation/102374/0103/Registers-in-AArch64---other-registers
	XZR = "xzr"
	X0  = "x0"
	X1  = "x1"
	X2  = "x2"
	X3  = "x3"
	X4  = "x4"
	X5  = "x5"
	X6  = "x6"
	X7  = "x7"
	X8  = "x8"
	X9  = "x9"
	X10 = "x10"
	X11 = "x11"
	X12 = "x12"
	X13 = "x13"
	X14 = "x14"
	X15 = "x15"
	// X16 Temporary Register.  --DO NOT USE--
	X16 = "x16"
	// X17 Temporary Register.  --DO NOT USE--
	X17 = "x17"
	X18 = "x18"
	X19 = "x19"
	X20 = "x20"
	X21 = "x21"
	X22 = "x22"
	X23 = "x23"
	X24 = "x24"
	X25 = "x25"
	X26 = "x26"
	X27 = "x27"
	X28 = "x28"
	// X29 FramePointer.  --DO NOT USE--
	X29 = "x29"
	// X30 LinkRegister.  --DO NOT WRITE--
	X30 = "x30"
	// SP Stack Pointer
	SP = "sp"
	// PC Program Counter
	PC = "pc"
)

func (r Register) String() string {
	return string(r)
}

func IsRegister(op string) bool {
	op = strings.ToLower(op)
	switch op {
	case XZR,
		X0, X1, X2, X3, X4, X5, X6, X7, X8, X9,
		X10, X11, X12, X13, X14, X15,
		X16, X17, X18, X19, X20, X21, X22, X23, X24, X25, X26, X27, X28, X29, X30,
		SP, PC:
		return true
	default:
		return false
	}
}
