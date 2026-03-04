package liveness

//import (
//	"golite/arm"
//	"slices"
//)
//
//var DEFAULT_INIT_AVAIL_REGISTERS []arm.Register = []arm.Register{
//	arm.X1, arm.X2, arm.X3, arm.X4, arm.X5, arm.X6, arm.X7, arm.X9,
//	arm.X10, arm.X11, arm.X12, arm.X13, arm.X14, arm.X15, arm.X19, arm.X20, arm.X21, arm.X22,
//	arm.X23, arm.X24, arm.X25, arm.X26, arm.X27, arm.X28,
//}
//
//// LvenessStack
//// A sorted stack of registers assignments.
//type LvenessStack struct {
//	availableRegisters []arm.Register
//	registersInUse     []*Register
//	registersInUseMap  map[string]*Register
//	staticStringMap    map[string]*arm.StaticString
//
//	stackPointer arm.Register
//	sorted       bool
//}
//
//// NewLvenessStack
////
////	Builds a new LvenessStack.
//func NewLvenessStack() *LvenessStack {
//	var avail []arm.Register
//	avail = append(avail, DEFAULT_INIT_AVAIL_REGISTERS...)
//	return &LvenessStack{
//		registersInUse:     make([]*Register, 0),
//		registersInUseMap:  make(map[string]*Register),
//		staticStringMap:    make(map[string]*arm.StaticString),
//		availableRegisters: avail,
//		stackPointer:       arm.SP,
//		sorted:             false,
//	}
//}
//
//// Insert
////
////	Will insert a new entry at the end of the list.  If it breaks sort order,
////		it will flag that fact and will sort before the next deletion.
//func (t *LvenessStack) Insert(register *Register) {
//	if !t.RegistersInUseHasNext() {
//		t.sorted = true
//	} else if register.end < t.registersInUse[len(t.registersInUse)-1].end {
//		t.sorted = false
//	}
//
//	t.registersInUseMap[register.name] = register
//	t.registersInUse = append(t.registersInUse, register)
//}
//
//// LazyAcquireArmRegister
////
//// Will get the next available register.
//func (t *LvenessStack) LazyAcquireArmRegister() arm.Register {
//	if len(t.availableRegisters) > 0 {
//		reg := t.availableRegisters[0]
//		t.availableRegisters = t.availableRegisters[1:]
//		return reg
//	}
//	return arm.SP
//}
//
//func (t *LvenessStack) GetRegister(register string) *Register {
//	return t.registersInUseMap[register]
//}
//
//// RemoveNextExpired
////
//// Will greedily remove the next available register in deletion order.
//// If the deletion order is not sorted, it will sort first.
//func (t *LvenessStack) RemoveNextExpired() *Register {
//	if !t.sorted {
//		slices.SortFunc(t.registersInUse, func(a, b *Register) int {
//			return a.end - b.end
//		})
//		t.sorted = true
//	}
//
//	var reg *Register = t.registersInUse[0]
//	t.availableRegisters = append(t.availableRegisters, reg.physical)
//	t.registersInUse = t.registersInUse[1:]
//	return reg
//}
//
//// RegistersInUseHasNext
//// True if there is anything in the stack, false otherwise
//func (t *LvenessStack) RegistersInUseHasNext() bool {
//	return len(t.registersInUse) > 0
//}
//
//// AvailRegisterStackHasNext
//// True if there is anything in the stack, false otherwise
//func (t *LvenessStack) AvailRegisterStackHasNext() bool {
//	return len(t.availableRegisters) > 0
//}
//
//// ToTable
//// Converts the stack to a table.  Does not preserve the stack ordering.
//func (t *LvenessStack) ToTable() map[string]*Register {
//	table := make(map[string]*Register)
//	for _, register := range t.registersInUse {
//		table[register.name] = register
//	}
//	return table
//}
//
//// Len
//// Length of the Stack
//func (t *LvenessStack) Len() int {
//	return len(t.registersInUse)
//}
//
//// IsSorted
//// Is the stack currently sorted.
//func (t *LvenessStack) IsSorted() bool {
//	return t.sorted
//}
//
//func (t *LvenessStack) GetNextStaticStringPostfix() int {
//	return len(t.staticStringMap) + 1
//}
//
//func (t *LvenessStack) AddStaticString(staticString *arm.StaticString) {
//	t.staticStringMap[staticString.String()] = staticString
//}
