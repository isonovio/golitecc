package arm

import (
	"testing"
)

func TestAddInstruction(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		wantOutput  string
	}{
		{
			name:        "register + register",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			wantOutput:  "ADD x0, x1, x2\t\t\t; x0 = x1 + x2",
		},
		{
			name:        "register + literal",
			destination: X1,
			op1:         "x2",
			op2:         "42",
			wantOutput:  "ADD x1, x2, #42\t\t\t; x1 = x2 + #42",
		},
		{
			name:        "literal + register",
			destination: X3,
			op1:         "100",
			op2:         "x4",
			wantOutput:  "ADD x3, #100, x4\t\t\t; x3 = #100 + x4",
		},
		{
			name:        "literal + literal",
			destination: X5,
			op1:         "10",
			op2:         "20",
			wantOutput:  "ADD x5, #10, #20\t\t\t; x5 = #10 + #20",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewAddInstruction(tt.destination, tt.op1, tt.op2)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("AddInstruction.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestAddInstructionDetailed(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		llvmOp1     string
		llvmOp2     string
		wantOutput  string
	}{
		{
			name:        "LLVM registers",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			llvmOp1:     "%_r1",
			llvmOp2:     "%_r2",
			wantOutput:  "ADD x0, x1, x2\t\t\t; x0 = x1 + x2",
		},
		{
			name:        "LLVM register and literal",
			destination: X3,
			op1:         "x4",
			op2:         "5",
			llvmOp1:     "%_r4",
			llvmOp2:     "5",
			wantOutput:  "ADD x3, x4, #5\t\t\t; x3 = x4 + #5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewAddInstructionDetailed(tt.destination, tt.op1, tt.op2, tt.llvmOp1, tt.llvmOp2)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("AddInstructionDetailed.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestSubInstruction(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		wantOutput  string
	}{
		{
			name:        "register - register",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			wantOutput:  "SUB x0, x1, x2\t\t\t; x0 = x1 + x2",
		},
		{
			name:        "register - literal",
			destination: X1,
			op1:         "x2",
			op2:         "42",
			wantOutput:  "SUB x1, x2, #42\t\t\t; x1 = x2 + #42",
		},
		{
			name:        "literal - register",
			destination: X3,
			op1:         "100",
			op2:         "x4",
			wantOutput:  "SUB x3, #100, x4\t\t\t; x3 = #100 + x4",
		},
		{
			name:        "literal - literal",
			destination: X5,
			op1:         "50",
			op2:         "20",
			wantOutput:  "SUB x5, #50, #20\t\t\t; x5 = #50 + #20",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewSubInstruction(tt.destination, tt.op1, tt.op2)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("SubInstruction.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestSubInstructionDetailed(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		llvmOp1     string
		llvmOp2     string
		wantOutput  string
	}{
		{
			name:        "LLVM registers",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			llvmOp1:     "%_r1",
			llvmOp2:     "%_r2",
			wantOutput:  "SUB x0, x1, x2\t\t\t; x0 = x1 + x2",
		},
		{
			name:        "LLVM register and literal",
			destination: X3,
			op1:         "x4",
			op2:         "10",
			llvmOp1:     "%_r4",
			llvmOp2:     "10",
			wantOutput:  "SUB x3, x4, #10\t\t\t; x3 = x4 + #10",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewSubInstructionDetailed(tt.destination, tt.op1, tt.op2, tt.llvmOp1, tt.llvmOp2)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("SubInstructionDetailed.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestMulInstruction(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		wantOutput  string
	}{
		{
			name:        "register * register",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			wantOutput:  "MUL x0, x1, x2\t\t\t; x0 = x1 + x2",
		},
		{
			name:        "register * literal",
			destination: X1,
			op1:         "x2",
			op2:         "5",
			wantOutput:  "MUL x1, x2, #5\t\t\t; x1 = x2 + #5",
		},
		{
			name:        "literal * register",
			destination: X3,
			op1:         "3",
			op2:         "x4",
			wantOutput:  "MUL x3, #3, x4\t\t\t; x3 = #3 + x4",
		},
		{
			name:        "literal * literal",
			destination: X5,
			op1:         "7",
			op2:         "8",
			wantOutput:  "MUL x5, #7, #8\t\t\t; x5 = #7 + #8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewMulInstruction(tt.destination, tt.op1, tt.op2)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("MulInstruction.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestMulInstructionDetailed(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		llvmOp1     string
		llvmOp2     string
		wantOutput  string
	}{
		{
			name:        "LLVM registers",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			llvmOp1:     "%_r1",
			llvmOp2:     "%_r2",
			wantOutput:  "MUL x0, x1, x2\t\t\t; x0 = x1 + x2",
		},
		{
			name:        "LLVM register and literal",
			destination: X3,
			op1:         "x4",
			op2:         "3",
			llvmOp1:     "%_r4",
			llvmOp2:     "3",
			wantOutput:  "MUL x3, x4, #3\t\t\t; x3 = x4 + #3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewMulInstructionDetailed(tt.destination, tt.op1, tt.op2, tt.llvmOp1, tt.llvmOp2)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("MulInstructionDetailed.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestDivInstruction(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		wantOutput  string
	}{
		{
			name:        "register / register",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			wantOutput:  "SDIV x0, x1, x2\t\t\t; x0 = x1 + x2",
		},
		{
			name:        "register / literal",
			destination: X1,
			op1:         "x2",
			op2:         "4",
			wantOutput:  "SDIV x1, x2, #4\t\t\t; x1 = x2 + #4",
		},
		{
			name:        "literal / register",
			destination: X3,
			op1:         "100",
			op2:         "x4",
			wantOutput:  "SDIV x3, #100, x4\t\t\t; x3 = #100 + x4",
		},
		{
			name:        "literal / literal",
			destination: X5,
			op1:         "64",
			op2:         "8",
			wantOutput:  "SDIV x5, #64, #8\t\t\t; x5 = #64 + #8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewDivInstruction(tt.destination, tt.op1, tt.op2)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("DivInstruction.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestDivInstructionDetailed(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		llvmOp1     string
		llvmOp2     string
		wantOutput  string
	}{
		{
			name:        "LLVM registers",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			llvmOp1:     "%_r1",
			llvmOp2:     "%_r2",
			wantOutput:  "SDIV x0, x1, x2\t\t\t; x0 = x1 + x2",
		},
		{
			name:        "LLVM register and literal",
			destination: X3,
			op1:         "x4",
			op2:         "2",
			llvmOp1:     "%_r4",
			llvmOp2:     "2",
			wantOutput:  "SDIV x3, x4, #2\t\t\t; x3 = x4 + #2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewDivInstructionDetailed(tt.destination, tt.op1, tt.op2, tt.llvmOp1, tt.llvmOp2)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("DivInstructionDetailed.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestSMAddLInstruction(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		op3         string
		wantOutput  string
	}{
		{
			name:        "register * register + register",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			op3:         "x3",
			wantOutput:  "SMADDL x0, x1, x2, x3\t\t\t; x0 = (x1 * x2) + x3",
		},
		{
			name:        "register * literal + register",
			destination: X1,
			op1:         "x2",
			op2:         "5",
			op3:         "x4",
			wantOutput:  "SMADDL x1, x2, #5, x4\t\t\t; x1 = (x2 * #5) + x4",
		},
		{
			name:        "literal * register + literal",
			destination: X5,
			op1:         "3",
			op2:         "x6",
			op3:         "10",
			wantOutput:  "SMADDL x5, #3, x6, #10\t\t\t; x5 = (#3 * x6) + #10",
		},
		{
			name:        "all literals",
			destination: X7,
			op1:         "2",
			op2:         "4",
			op3:         "8",
			wantOutput:  "SMADDL x7, #2, #4, #8\t\t\t; x7 = (#2 * #4) + #8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewSMAddLInstruction(tt.destination, tt.op1, tt.op2, tt.op3)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("SMAddLInstruction.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestSMAddLInstructionDetailed(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		op3         string
		llvmOp1     string
		llvmOp2     string
		llvmOp3     string
		wantOutput  string
	}{
		{
			name:        "LLVM registers",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			op3:         "x3",
			llvmOp1:     "%_r1",
			llvmOp2:     "%_r2",
			llvmOp3:     "%_r3",
			wantOutput:  "SMADDL x0, x1, x2, x3\t\t\t; x0 = (#%_r1 * #%_r2) + #%_r3",
		},
		{
			name:        "LLVM mixed",
			destination: X4,
			op1:         "x5",
			op2:         "3",
			op3:         "x6",
			llvmOp1:     "%_r5",
			llvmOp2:     "3",
			llvmOp3:     "%_r6",
			wantOutput:  "SMADDL x4, x5, #3, x6\t\t\t; x4 = (#%_r5 * #3) + #%_r6",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewSMAddLInstructionDetailed(tt.destination, tt.op1, tt.op2, tt.op3, tt.llvmOp1, tt.llvmOp2, tt.llvmOp3)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("SMAddLInstructionDetailed.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestSMSubLInstruction(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		op3         string
		wantOutput  string
	}{
		{
			name:        "register * register - register",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			op3:         "x3",
			wantOutput:  "SMSUBL x0, x1, x2, x3\t\t\t; x0 = (x1 * x2) + x3",
		},
		{
			name:        "register * literal - register",
			destination: X1,
			op1:         "x2",
			op2:         "5",
			op3:         "x4",
			wantOutput:  "SMSUBL x1, x2, #5, x4\t\t\t; x1 = (x2 * #5) + x4",
		},
		{
			name:        "literal * register - literal",
			destination: X5,
			op1:         "3",
			op2:         "x6",
			op3:         "10",
			wantOutput:  "SMSUBL x5, #3, x6, #10\t\t\t; x5 = (#3 * x6) + #10",
		},
		{
			name:        "all literals",
			destination: X7,
			op1:         "2",
			op2:         "4",
			op3:         "8",
			wantOutput:  "SMSUBL x7, #2, #4, #8\t\t\t; x7 = (#2 * #4) + #8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewSMSubLInstruction(tt.destination, tt.op1, tt.op2, tt.op3)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("SMSubLInstruction.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestSMSubLInstructionDetailed(t *testing.T) {
	tests := []struct {
		name        string
		destination Register
		op1         string
		op2         string
		op3         string
		llvmOp1     string
		llvmOp2     string
		llvmOp3     string
		wantOutput  string
	}{
		{
			name:        "LLVM registers",
			destination: X0,
			op1:         "x1",
			op2:         "x2",
			op3:         "x3",
			llvmOp1:     "%_r1",
			llvmOp2:     "%_r2",
			llvmOp3:     "%_r3",
			wantOutput:  "SMSUBL x0, x1, x2, x3\t\t\t; x0 = (#%_r1 * #%_r2) + #%_r3",
		},
		{
			name:        "LLVM mixed",
			destination: X4,
			op1:         "x5",
			op2:         "3",
			op3:         "x6",
			llvmOp1:     "%_r5",
			llvmOp2:     "3",
			llvmOp3:     "%_r6",
			wantOutput:  "SMSUBL x4, x5, #3, x6\t\t\t; x4 = (#%_r5 * #3) + #%_r6",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := NewSMSubLInstructionDetailed(tt.destination, tt.op1, tt.op2, tt.op3, tt.llvmOp1, tt.llvmOp2, tt.llvmOp3)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("SMSubLInstructionDetailed.String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestReduceToMultiplyAdd(t *testing.T) {
	tests := []struct {
		name        string
		mulInstr    MulInstruction
		addInstr    AddInstruction
		destination Register
		wantOutput  string
	}{
		{
			name: "basic reduction",
			mulInstr: MulInstruction{
				destination: X0,
				op1:         "x1",
				op2:         "x2",
				llvmOp1:     "x1",
				llvmOp2:     "x2",
			},
			addInstr: AddInstruction{
				destination: X0,
				op1:         "x0",
				op2:         "x3",
				llvmOp1:     "x0",
				llvmOp2:     "x3",
			},
			destination: X4,
			wantOutput:  "SMADDL x4, x1, x2, x3\t\t\t; x4 = ( * ) + ",
		},
		{
			name: "with literals",
			mulInstr: MulInstruction{
				destination: X5,
				op1:         "x6",
				op2:         "#5",
				llvmOp1:     "x6",
				llvmOp2:     "#5",
			},
			addInstr: AddInstruction{
				destination: X5,
				op1:         "x5",
				op2:         "#10",
				llvmOp1:     "x5",
				llvmOp2:     "#10",
			},
			destination: X7,
			wantOutput:  "SMADDL x7, x6, #5, #10\t\t\t; x7 = ( * ) + ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := ReduceToMultiplyAdd(tt.mulInstr, tt.addInstr, tt.destination)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("ReduceToMultiplyAdd().String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestReduceToMultiplySub(t *testing.T) {
	tests := []struct {
		name        string
		mulInstr    MulInstruction
		subInstr    SubInstruction
		destination Register
		wantOutput  string
	}{
		{
			name: "basic reduction",
			mulInstr: MulInstruction{
				destination: X0,
				op1:         "x1",
				op2:         "x2",
				llvmOp1:     "x1",
				llvmOp2:     "x2",
			},
			subInstr: SubInstruction{
				destination: X0,
				op1:         "x0",
				op2:         "x3",
				llvmOp1:     "x0",
				llvmOp2:     "x3",
			},
			destination: X4,
			wantOutput:  "SMSUBL x4, x1, x2, x3\t\t\t; x4 = ( * ) + ",
		},
		{
			name: "with literals",
			mulInstr: MulInstruction{
				destination: X5,
				op1:         "x6",
				op2:         "#5",
				llvmOp1:     "x6",
				llvmOp2:     "#5",
			},
			subInstr: SubInstruction{
				destination: X5,
				op1:         "x5",
				op2:         "#10",
				llvmOp1:     "x5",
				llvmOp2:     "#10",
			},
			destination: X7,
			wantOutput:  "SMSUBL x7, x6, #5, #10\t\t\t; x7 = ( * ) + ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instr := ReduceToMultiplySub(tt.mulInstr, tt.subInstr, tt.destination)
			if got := instr.String(); got != tt.wantOutput {
				t.Errorf("ReduceToMultiplySub().String() = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

func TestConvertLlvmLiteralToArmLiteral(t *testing.T) {
	tests := []struct {
		name    string
		op1     string
		op2     string
		wantOp1 string
		wantOp2 string
	}{
		{
			name:    "both registers",
			op1:     "X1",
			op2:     "X2",
			wantOp1: "X1",
			wantOp2: "X2",
		},
		{
			name:    "register and literal",
			op1:     "X1",
			op2:     "42",
			wantOp1: "X1",
			wantOp2: "#42",
		},
		{
			name:    "literal and register",
			op1:     "100",
			op2:     "X5",
			wantOp1: "#100",
			wantOp2: "X5",
		},
		{
			name:    "both literals",
			op1:     "10",
			op2:     "20",
			wantOp1: "#10",
			wantOp2: "#20",
		},
		{
			name:    "LLVM-style names",
			op1:     "%_r1",
			op2:     "%_r2",
			wantOp1: "#%_r1",
			wantOp2: "#%_r2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotOp1, gotOp2 := ConvertLlvmLiteralToArmLiteral(tt.op1, tt.op2)
			if gotOp1 != tt.wantOp1 {
				t.Errorf("ConvertLlvmLiteralToArmLiteral() gotOp1 = %q, want %q", gotOp1, tt.wantOp1)
			}
			if gotOp2 != tt.wantOp2 {
				t.Errorf("ConvertLlvmLiteralToArmLiteral() gotOp2 = %q, want %q", gotOp2, tt.wantOp2)
			}
		})
	}
}
