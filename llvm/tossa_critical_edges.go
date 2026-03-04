package llvm

// the implementation of IR lowering guarantees that there are no critical edges
func (fn *InternFunc) RemoveCriticalEdges() {
	for _, b := range fn.blocks {
		for _, c := range b.children {
			if len(b.children) > 1 && len(c.parents) > 1 {
				panic("critical edge")
			}
		}
	}
}
