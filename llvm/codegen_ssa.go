package llvm

func (fn *InternFunc) ToSSA() {
	type Phi map[int]*Value // block -> value
	type Out map[string]Phi // variable -> phi
	type Outs map[int]Out   // block -> out
	outs := make(Outs)
	for _, b := range fn.blocks {
		outs[b.id] = make(Out)
	}
}
