package liveness

import "slices"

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
	if register.end < t.livenessDeletionStack[len(t.livenessDeletionStack)-1].end {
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
