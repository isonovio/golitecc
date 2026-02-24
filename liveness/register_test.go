package liveness

import (
	"golite/arm"
	"testing"
)

func TestNewRegister(t *testing.T) {
	type args struct {
		name     string
		start    int
		end      int
		physical arm.Register
	}
	tests := []struct {
		name string
		args args
		want *Register
	}{
		{
			name: "Create register with X0",
			args: args{
				name:     "%_r1",
				start:    1,
				end:      10,
				physical: arm.X0,
			},
			want: &Register{
				name:        "%_r1",
				start:       1,
				end:         10,
				physical:    arm.X0,
				spillOffset: 10,
			},
		},
		{
			name: "Create register with X1",
			args: args{
				name:     "%_r2",
				start:    5,
				end:      15,
				physical: arm.X1,
			},
			want: &Register{
				name:        "%_r2",
				start:       5,
				end:         15,
				physical:    arm.X1,
				spillOffset: 15,
			},
		},
		{
			name: "Create register with zero start",
			args: args{
				name:     "%_r0",
				start:    0,
				end:      5,
				physical: arm.X2,
			},
			want: &Register{
				name:        "%_r0",
				start:       0,
				end:         5,
				physical:    arm.X2,
				spillOffset: 5,
			},
		},
		{
			name: "Create register with large end value",
			args: args{
				name:     "%_r100",
				start:    50,
				end:      1000,
				physical: arm.X10,
			},
			want: &Register{
				name:        "%_r100",
				start:       50,
				end:         1000,
				physical:    arm.X10,
				spillOffset: 1000,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewRegister(tt.args.name, tt.args.start, tt.args.end, tt.args.physical)
			if got.name != tt.want.name {
				t.Errorf("NewRegister().name = %v, want %v", got.name, tt.want.name)
			}
			if got.start != tt.want.start {
				t.Errorf("NewRegister().start = %v, want %v", got.start, tt.want.start)
			}
			if got.end != tt.want.end {
				t.Errorf("NewRegister().end = %v, want %v", got.end, tt.want.end)
			}
			if got.physical != tt.want.physical {
				t.Errorf("NewRegister().physical = %v, want %v", got.physical, tt.want.physical)
			}
			if got.spillOffset != tt.want.spillOffset {
				t.Errorf("NewRegister().spillOffset = %v, want %v", got.spillOffset, tt.want.spillOffset)
			}
		})
	}
}

func TestRegister_String(t *testing.T) {
	tests := []struct {
		name string
		r    *Register
		want string
	}{
		{
			name: "String representation with X0",
			r:    NewRegister("%_r1", 1, 10, arm.X0),
			want: `*liveness.Register{name: "%_r1", start/end: (1, 10), physical: "x0"}`,
		},
		{
			name: "String representation with X1",
			r:    NewRegister("%_r2", 5, 15, arm.X1),
			want: `*liveness.Register{name: "%_r2", start/end: (5, 15), physical: "x1"}`,
		},
		{
			name: "String representation with X10",
			r:    NewRegister("%_temp", 0, 100, arm.X10),
			want: `*liveness.Register{name: "%_temp", start/end: (0, 100), physical: "x10"}`,
		},
		{
			name: "String representation with same start/end",
			r:    NewRegister("%_r0", 5, 5, arm.X2),
			want: `*liveness.Register{name: "%_r0", start/end: (5, 5), physical: "x2"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.String(); got != tt.want {
				t.Errorf("Register.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRegister_Name(t *testing.T) {
	tests := []struct {
		name string
		r    *Register
		want string
	}{
		{
			name: "Get name from register",
			r:    NewRegister("%_r1", 1, 10, arm.X0),
			want: "%_r1",
		},
		{
			name: "Get name with underscores",
			r:    NewRegister("%_temp_var", 5, 15, arm.X1),
			want: "%_temp_var",
		},
		{
			name: "Get empty name",
			r:    NewRegister("", 0, 5, arm.X2),
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.Name(); got != tt.want {
				t.Errorf("Register.Name() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRegister_Start(t *testing.T) {
	tests := []struct {
		name string
		r    *Register
		want int
	}{
		{
			name: "Get start value",
			r:    NewRegister("%_r1", 1, 10, arm.X0),
			want: 1,
		},
		{
			name: "Get zero start",
			r:    NewRegister("%_r2", 0, 15, arm.X1),
			want: 0,
		},
		{
			name: "Get large start value",
			r:    NewRegister("%_r3", 1000, 2000, arm.X2),
			want: 1000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.Start(); got != tt.want {
				t.Errorf("Register.Start() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRegister_End(t *testing.T) {
	tests := []struct {
		name string
		r    *Register
		want int
	}{
		{
			name: "Get end value",
			r:    NewRegister("%_r1", 1, 10, arm.X0),
			want: 10,
		},
		{
			name: "Get zero end",
			r:    NewRegister("%_r2", 0, 0, arm.X1),
			want: 0,
		},
		{
			name: "Get large end value",
			r:    NewRegister("%_r3", 1000, 5000, arm.X2),
			want: 5000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.End(); got != tt.want {
				t.Errorf("Register.End() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRegister_Physical(t *testing.T) {
	tests := []struct {
		name string
		r    *Register
		want arm.Register
	}{
		{
			name: "Get X0 register",
			r:    NewRegister("%_r1", 1, 10, arm.X0),
			want: arm.X0,
		},
		{
			name: "Get X1 register",
			r:    NewRegister("%_r2", 5, 15, arm.X1),
			want: arm.X1,
		},
		{
			name: "Get X10 register",
			r:    NewRegister("%_r3", 0, 100, arm.X10),
			want: arm.X10,
		},
		{
			name: "Get X28 register",
			r:    NewRegister("%_r4", 10, 20, arm.X28),
			want: arm.X28,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.Physical(); got != tt.want {
				t.Errorf("Register.Physical() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRegister_AllMethods(t *testing.T) {
	// Integration test: create a register and verify all getter methods
	name := "%_integration_test"
	start := 42
	end := 100
	physical := arm.X5

	r := NewRegister(name, start, end, physical)

	if r.Name() != name {
		t.Errorf("Name() = %v, want %v", r.Name(), name)
	}
	if r.Start() != start {
		t.Errorf("Start() = %v, want %v", r.Start(), start)
	}
	if r.End() != end {
		t.Errorf("End() = %v, want %v", r.End(), end)
	}
	if r.Physical() != physical {
		t.Errorf("Physical() = %v, want %v", r.Physical(), physical)
	}

	expectedString := `*liveness.Register{name: "%_integration_test", start/end: (42, 100), physical: "x5"}`
	if r.String() != expectedString {
		t.Errorf("String() = %v, want %v", r.String(), expectedString)
	}
}

