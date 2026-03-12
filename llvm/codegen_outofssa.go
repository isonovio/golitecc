package llvm

func (fn *InternFunc) OutOfSSA() *OOSFunc {
	oosFn := NewOOSFunc(fn)

	// generate mov pseudo instructions
	movs := map[*Block][]*MovInstr{}
	for _, b := range fn.blocks {
		movs[b] = []*MovInstr{}
	}
	for _, b := range fn.blocks {
		for _, i := range b.instrs {
			assignInstr, ok := i.(*AssignInstr)
			if !ok {
				break
			}
			phiInstr, ok := assignInstr.src.(*PhiInstr)
			if !ok {
				break
			}
			dst := assignInstr.dst.(*Register)
			for parent, src := range phiInstr.phi {
				movInstr := NewMovInstr(dst, src)
				movs[parent] = append(movs[parent], movInstr)
			}
		}
	}

	// linearize instructions
	for _, b := range fn.blocks {
		oosBlock := oosFn.AddBlock(b)
		for _, i := range b.instrs {
			if assignInstr, ok := i.(*AssignInstr); ok {
				if _, ok := assignInstr.src.(*PhiInstr); ok {
					continue
				}
			}
			oosBlock.AddInstr(i)
		}
		for _, i := range movs[b] {
			oosBlock.AddInstr(i)
		}
		oosBlock.AddInstr(b.terminator)
	}

	return oosFn
}
