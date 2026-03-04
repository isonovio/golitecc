package arm

// func TestRegisterString(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		reg  Register
// 		want string
// 	}{
// 		{"XZR string", XZR, "xzr"},
// 		{"X0 string", X0, "x0"},
// 		{"X10 string", X10, "x10"},
// 		{"SP string", SP, "sp"},
// 		{"PC string", PC, "pc"},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if got := tt.reg.String(); got != tt.want {
// 				t.Errorf("Register.String() = %q, want %q", got, tt.want)
// 			}
// 		})
// 	}
// }

// func TestIsRegister(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		op   string
// 		want bool
// 	}{
// 		{"valid XZR", XZR, true},
// 		{"valid X0", X0, true},
// 		{"valid X15", X15, true},
// 		{"valid X16", X16, true},
// 		{"valid X30", X30, true},
// 		{"valid SP", SP, true},
// 		{"valid PC", PC, true},
// 		{"invalid empty", "", false},
// 		{"invalid x31", "x31", false},
// 		{"invalid trailing space", "x0 ", false},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if got := IsRegister(tt.op); got != tt.want {
// 				t.Errorf("IsRegister(%q) = %v, want %v", tt.op, got, tt.want)
// 			}
// 		})
// 	}
// }
