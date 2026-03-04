package liveness

// import (
// 	"golite/arm"
// 	"testing"
// )

// func TestDeletionStack_Insert(t1 *testing.T) {
// 	type fields struct {
// 		livenessDeletionStack []*Register
// 		sorted                bool
// 	}
// 	type args struct {
// 		register *Register
// 	}
// 	tests := []struct {
// 		name   string
// 		fields fields
// 		args   []args
// 	}{
// 		{
// 			name: "Test creation, insert nothing",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			args: make([]args, 0),
// 		},
// 		{
// 			name: "Test creation, insert one",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			args: append(make([]args, 0), args{
// 				register: NewRegister(
// 					"%_r1",
// 					1,
// 					10,
// 					arm.X0),
// 			}),
// 		},
// 		{
// 			name: "Test creation, insert two in order",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			args: append(make([]args, 0), args{
// 				register: NewRegister(
// 					"%_r1",
// 					1,
// 					10,
// 					arm.X0),
// 			}, args{
// 				register: NewRegister(
// 					"%_r2",
// 					3,
// 					13,
// 					arm.X1),
// 			}),
// 		},
// 		{
// 			name: "Test creation, insert two out of order",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			args: append(make([]args, 0), args{
// 				register: NewRegister(
// 					"%_r1",
// 					1,
// 					13,
// 					arm.X0),
// 			}, args{
// 				register: NewRegister(
// 					"%_r2",
// 					3,
// 					10,
// 					arm.X1),
// 			}),
// 		},
// 	}
// 	for _, tt := range tests {
// 		t1.Run(tt.name, func(t1 *testing.T) {
// 			t := &LvenessStack{
// 				livenessDeletionStack: tt.fields.livenessDeletionStack,
// 				sorted:                tt.fields.sorted,
// 			}
// 			for _, arg := range tt.args {
// 				t.Insert(arg.register)
// 			}
// 		})
// 	}
// }

// func TestDeletionStack_Delete(t1 *testing.T) {
// 	type fields struct {
// 		livenessDeletionStack []*Register
// 		sorted                bool
// 	}
// 	type args struct {
// 		register *Register
// 	}
// 	tests := []struct {
// 		name   string
// 		fields fields
// 		args   []args
// 	}{
// 		{
// 			name: "Test creation, insert nothing",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			args: make([]args, 0),
// 		},
// 		{
// 			name: "Test creation, insert one",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			args: append(make([]args, 0), args{
// 				register: NewRegister(
// 					"%_r1",
// 					1,
// 					10,
// 					arm.X0),
// 			}),
// 		},
// 		{
// 			name: "Test creation, insert two in order",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			args: append(make([]args, 0), args{
// 				register: NewRegister(
// 					"%_r1",
// 					1,
// 					10,
// 					arm.X0),
// 			}, args{
// 				register: NewRegister(
// 					"%_r2",
// 					3,
// 					13,
// 					arm.X1),
// 			}),
// 		},
// 		{
// 			name: "Test creation, insert two out of order",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			args: append(make([]args, 0), args{
// 				register: NewRegister(
// 					"%_r1",
// 					1,
// 					13,
// 					arm.X0),
// 			}, args{
// 				register: NewRegister(
// 					"%_r2",
// 					3,
// 					10,
// 					arm.X1),
// 			}),
// 		},
// 	}
// 	for _, tt := range tests {
// 		t1.Run(tt.name, func(t1 *testing.T) {
// 			t := &LvenessStack{
// 				livenessDeletionStack: tt.fields.livenessDeletionStack,
// 				sorted:                tt.fields.sorted,
// 			}
// 			for _, arg := range tt.args {
// 				t.Insert(arg.register)
// 			}
// 			var oldReg *Register = nil
// 			for t.HasNext() {
// 				reg := t.RemoveNext()
// 				if oldReg != nil {
// 					if reg.end < oldReg.end {
// 						t1.Errorf("Register %s was out of order.  Expected %s >= %s", reg.name, reg, oldReg)
// 					} else {
// 						t1.Logf("Register %s will expire before %s", oldReg, reg)
// 					}
// 				}
// 				oldReg = reg
// 			}
// 		})
// 	}
// }

// func TestDeletionStack_Len(t1 *testing.T) {
// 	type fields struct {
// 		livenessDeletionStack []*Register
// 		sorted                bool
// 	}
// 	tests := []struct {
// 		name   string
// 		fields fields
// 		want   int
// 	}{
// 		{
// 			name: "Empty stack",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			want: 0,
// 		},
// 		{
// 			name: "Stack with one register",
// 			fields: fields{
// 				livenessDeletionStack: []*Register{
// 					NewRegister("%_r1", 1, 10, arm.X0),
// 				},
// 				sorted: false,
// 			},
// 			want: 1,
// 		},
// 		{
// 			name: "Stack with multiple registers",
// 			fields: fields{
// 				livenessDeletionStack: []*Register{
// 					NewRegister("%_r1", 1, 10, arm.X0),
// 					NewRegister("%_r2", 3, 13, arm.X1),
// 					NewRegister("%_r3", 5, 15, arm.X2),
// 				},
// 				sorted: false,
// 			},
// 			want: 3,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t1.Run(tt.name, func(t1 *testing.T) {
// 			t := &LvenessStack{
// 				livenessDeletionStack: tt.fields.livenessDeletionStack,
// 				sorted:                tt.fields.sorted,
// 			}
// 			if got := t.Len(); got != tt.want {
// 				t1.Errorf("LvenessStack.Len() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

// func TestDeletionStack_IsSorted(t1 *testing.T) {
// 	type fields struct {
// 		livenessDeletionStack []*Register
// 		sorted                bool
// 	}
// 	tests := []struct {
// 		name   string
// 		fields fields
// 		want   bool
// 	}{
// 		{
// 			name: "Empty stack is sorted",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			want: false,
// 		},
// 		{
// 			name: "Stack marked as sorted",
// 			fields: fields{
// 				livenessDeletionStack: []*Register{
// 					NewRegister("%_r1", 1, 10, arm.X0),
// 				},
// 				sorted: true,
// 			},
// 			want: true,
// 		},
// 		{
// 			name: "Stack marked as unsorted",
// 			fields: fields{
// 				livenessDeletionStack: []*Register{
// 					NewRegister("%_r1", 1, 13, arm.X0),
// 					NewRegister("%_r2", 3, 10, arm.X1),
// 				},
// 				sorted: false,
// 			},
// 			want: false,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t1.Run(tt.name, func(t1 *testing.T) {
// 			t := &LvenessStack{
// 				livenessDeletionStack: tt.fields.livenessDeletionStack,
// 				sorted:                tt.fields.sorted,
// 			}
// 			if got := t.IsSorted(); got != tt.want {
// 				t1.Errorf("LvenessStack.IsSorted() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

// func TestDeletionStack_ToTable(t1 *testing.T) {
// 	type fields struct {
// 		livenessDeletionStack []*Register
// 		sorted                bool
// 	}
// 	tests := []struct {
// 		name   string
// 		fields fields
// 		want   map[string]*Register
// 	}{
// 		{
// 			name: "Empty stack to table",
// 			fields: fields{
// 				livenessDeletionStack: make([]*Register, 0),
// 				sorted:                false,
// 			},
// 			want: map[string]*Register{},
// 		},
// 		{
// 			name: "Single register to table",
// 			fields: fields{
// 				livenessDeletionStack: []*Register{
// 					NewRegister("%_r1", 1, 10, arm.X0),
// 				},
// 				sorted: false,
// 			},
// 			want: map[string]*Register{
// 				"%_r1": NewRegister("%_r1", 1, 10, arm.X0),
// 			},
// 		},
// 		{
// 			name: "Multiple registers to table",
// 			fields: fields{
// 				livenessDeletionStack: []*Register{
// 					NewRegister("%_r1", 1, 10, arm.X0),
// 					NewRegister("%_r2", 3, 13, arm.X1),
// 					NewRegister("%_r3", 5, 15, arm.X2),
// 				},
// 				sorted: false,
// 			},
// 			want: map[string]*Register{
// 				"%_r1": NewRegister("%_r1", 1, 10, arm.X0),
// 				"%_r2": NewRegister("%_r2", 3, 13, arm.X1),
// 				"%_r3": NewRegister("%_r3", 5, 15, arm.X2),
// 			},
// 		},
// 	}
// 	for _, tt := range tests {
// 		t1.Run(tt.name, func(t1 *testing.T) {
// 			t := &LvenessStack{
// 				livenessDeletionStack: tt.fields.livenessDeletionStack,
// 				sorted:                tt.fields.sorted,
// 			}
// 			got := t.ToTable()
// 			if len(got) != len(tt.want) {
// 				t1.Errorf("LvenessStack.ToTable() returned map with %v entries, want %v", len(got), len(tt.want))
// 			}
// 			for key, wantReg := range tt.want {
// 				gotReg, ok := got[key]
// 				if !ok {
// 					t1.Errorf("LvenessStack.ToTable() missing key %v", key)
// 					continue
// 				}
// 				if gotReg.name != wantReg.name || gotReg.start != wantReg.start || gotReg.end != wantReg.end {
// 					t1.Errorf("LvenessStack.ToTable()[%v] = %v, want %v", key, gotReg, wantReg)
// 				}
// 			}
// 		})
// 	}
// }
