package arm

type Register string

const (
	X0  Register = "x0"
	X1  Register = "x1"
	X2  Register = "x2"
	X3  Register = "x3"
	X4  Register = "x4"
	X5  Register = "x5"
	X6  Register = "x6"
	X7  Register = "x7"
	X8  Register = "x8"
	X9  Register = "x9"
	X10 Register = "x10"
	X11 Register = "x11"
	X12 Register = "x12"
	X13 Register = "x13"
	X14 Register = "x14"
	X15 Register = "x15"
	X16 Register = "x16" // X16 Temporary Register.  --DO NOT USE--
	X17 Register = "x17" // X17 Temporary Register.  --DO NOT USE--
	X18 Register = "x18"
	X19 Register = "x19"
	X20 Register = "x20"
	X21 Register = "x21"
	X22 Register = "x22"
	X23 Register = "x23"
	X24 Register = "x24"
	X25 Register = "x25"
	X26 Register = "x26"
	X27 Register = "x27"
	X28 Register = "x28"
	X29 Register = "x29" // X29 FramePointer.  --DO NOT USE--
	X30 Register = "x30" // X30 LinkRegister.  --DO NOT WRITE--
	SP  Register = "sp"  // SP Stack Pointer
	PC  Register = "pc"  // PC Program Counter
)

var ArgRegisters []Register = []Register{X0, X1, X2, X3, X4, X5, X6, X7}
var CallerSaved []Register = []Register{X0, X1, X2, X3, X4, X5, X6, X7, X9, X10, X11, X12, X13, X14, X15}
var CalleeSaved []Register = []Register{X19, X20, X21, X22, X23, X24, X25, X26, X27, X28}
var Scratch []Register = []Register{X16, X17}

func (r Register) ToArm() string {
	return string(r)
}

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
