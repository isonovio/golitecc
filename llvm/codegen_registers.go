package llvm

import (
	"golite/arm"
	"golite/liveness"
	"slices"
)

func (fn *OOSFunc) AllocRegisters() {
	// sort by start
	registers := fn.RegistersSortedByStart()

	avail := append(make([]arm.Register, 0), liveness.DEFAULT_INIT_AVAIL_REGISTERS...)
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
			reg.physical = avail[0]
			avail = avail[1:]
			i := 0
			for i < len(inUse) && inUse[i].end < reg.end {
				i++
			}
			inUse = slices.Insert(inUse, i, reg)
			fn.usedRegs[reg.physical] = true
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

	fn.spill = spill
}
