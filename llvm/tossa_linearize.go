package llvm

// linearize cfg blocks
// use reversed postorder
func (fn *InternFunc) LinearizeBlocks() {
	type frame struct {
		b *Block // block
		i int    // next child to visit
	}

	n := len(fn.blocks)
	orderIdx := n - 1

	visited := make([]bool, n)
	visited[0] = true
	order := make([]*Block, n)
	start := fn.GetEntryBlock()
	stack := []frame{{b: start, i: len(start.children) - 1}}

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		v := top.b

		if top.i >= 0 {
			w := v.children[top.i]
			top.i--

			if !visited[w.id] {
				visited[w.id] = true
				stack = append(stack, frame{b: w, i: len(w.children) - 1})
			}
			continue
		}

		// finished exploring v
		order[orderIdx] = v
		orderIdx--
		stack = stack[:len(stack)-1]
	}

	fn.blocks = order
}
