package liveness

import (
	"slices"
)

// DeletionStack
// A sorted stack of registers assignments.
type DeletionStack struct {
	livenessDeletionStack []*Register

	sorted bool
}

// NewDeletionStack
//
//	Builds a new DeletionStack.
func NewDeletionStack() *DeletionStack {
	return &DeletionStack{
		livenessDeletionStack: make([]*Register, 0),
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
