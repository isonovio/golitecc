package liveness

import (
	"golite/arm"
	"slices"
)

// DeletionStack
// A sorted stack of registers assignments.
type DeletionStack struct {
	availableRegisters []arm.Register

	livenessDeletionStack []*Register
	staticStringMap       map[string]arm.StaticString

	stackPointer arm.Register
	sorted       bool
}

// NewDeletionStack
//
//	Builds a new DeletionStack.
func NewDeletionStack() *DeletionStack {
	var avail []arm.Register
	avail = append(avail, arm.XZR,
		arm.X0, arm.X1, arm.X2, arm.X3, arm.X4, arm.X5, arm.X6, arm.X7, arm.X9,
		arm.X10, arm.X11, arm.X12, arm.X13, arm.X14, arm.X15, arm.X19, arm.X20, arm.X21, arm.X22,
		arm.X23, arm.X24, arm.X25, arm.X26, arm.X27, arm.X28)
	return &DeletionStack{
		livenessDeletionStack: make([]*Register, 0),
		availableRegisters:    avail,
		stackPointer:          arm.SP,
		sorted:                false,
	}
}

// Insert
//
//	Will insert a new entry at the end of the list.  If it breaks sort order,
//		it will flag that fact and will sort before the next deletion.
func (t *DeletionStack) Insert(register *Register) {
	if !t.HasNext() {
		t.sorted = true
	} else if register.end < t.livenessDeletionStack[len(t.livenessDeletionStack)-1].end {
		t.sorted = false
	}

	t.livenessDeletionStack = append(t.livenessDeletionStack, register)
}

func (t *DeletionStack) AllocateNewRegister() arm.Register {
	var a arm.Register
	if len(t.availableRegisters) > 0 {
		a = t.availableRegisters[0]
		t.availableRegisters = t.availableRegisters[1:]
	} else {
		a = t.stackPointer
	}
	return a
}

// RemoveNext
//
// Will greedily remove the next available register in deletion order.
// If the deletion order is not sorted, it will sort first.
func (t *DeletionStack) RemoveNext() *Register {
	if !t.sorted {
		slices.SortFunc(t.livenessDeletionStack, func(a, b *Register) int {
			return a.end - b.end
		})
		t.sorted = true
	}

	var reg *Register = t.livenessDeletionStack[0]
	t.availableRegisters = append(t.availableRegisters, reg.physical)
	t.livenessDeletionStack = t.livenessDeletionStack[1:]
	return reg
}

// HasNext
// True if there is anything in the stack, false otherwise
func (t *DeletionStack) HasNext() bool {
	return len(t.livenessDeletionStack) > 0
}

// ToTable
// Converts the stack to a table.  Does not preserve the stack ordering.
func (t *DeletionStack) ToTable() map[string]*Register {
	table := make(map[string]*Register)
	for _, register := range t.livenessDeletionStack {
		table[register.name] = register
	}
	return table
}

// Len
// Length of the Stack
func (t *DeletionStack) Len() int {
	return len(t.livenessDeletionStack)
}

// IsSorted
// Is the stack currently sorted.
func (t *DeletionStack) IsSorted() bool {
	return t.sorted
}

func (t *DeletionStack) GetNextRegister() arm.Register {
	//TODO
	return arm.X1
}

func (t *DeletionStack) GetRegisterFor(args string) arm.Register {
	//TODO
	return arm.X1
}
