package llvm

import (
	"golite/arm"
	"slices"
)

func (fn *OOSFunc) AllocRegisters() {
	// sort by start
	registers := fn.RegistersSortedByStart()

	// avail := []arm.Register{
	// 	arm.X1, arm.X2, arm.X3, arm.X4, arm.X5, arm.X6, arm.X7, arm.X9,
	// 	arm.X10, arm.X11, arm.X12, arm.X13, arm.X14, arm.X15, arm.X19,
	// 	arm.X20, arm.X21, arm.X22, arm.X23, arm.X24, arm.X25, arm.X26, arm.X27, arm.X28,
	// }
	avail := []arm.Register{
		arm.X1, arm.X2, arm.X3,
	}
	inUse := []*OOSRegister{} // sorted by end ascending
	spill := 0

	for _, reg := range registers {
		// remove dead
		for len(inUse) > 0 {
			first := inUse[0]
			if first.end < reg.start {
				inUse = inUse[1:]
				avail = append(avail, first.physical)
			} else {
				break
			}
		}

		if availCnt := len(avail); availCnt > 0 {
			reg.physical = avail[availCnt-1]
			avail = avail[:availCnt-1]
			i := 0
			for i < len(inUse) && inUse[i].end < reg.end {
				i++
			}
			inUse = slices.Insert(inUse, i, reg)
		} else {
			last := inUse[len(inUse)-1]
			if reg.end < last.end {
				// spill last
				inUse = inUse[:len(inUse)-1]
				last.spillOffset = spill
				spill++
				// insert new
				reg.physical = last.physical
				i := 0
				for i < len(inUse) && inUse[i].end < reg.end {
					i++
				}
				inUse = slices.Insert(inUse, i, reg)
			} else {
				// spill new
				reg.spillOffset = spill
				spill++
			}
		}
	}
}
