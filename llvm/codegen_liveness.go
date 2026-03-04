package llvm

import (
	"golite/arm"
	"golite/liveness"
	"maps"
	"slices"
)

type OOSRegister struct {
	name        string
	start       int // -1 for at function start
	end         int
	physical    arm.Register
	spillOffset int // 0-indexing, -1 for not spilling
}

func NewOOSRegister(name string, start, end int, physical arm.Register) *OOSRegister {
	return &OOSRegister{name: name, start: start, end: end, physical: physical, spillOffset: -1}
}
func (r *OOSRegister) ToLivenessRegister() *liveness.Register {
	return liveness.NewRegisterWithSpill(r.name, r.start, r.end, r.physical, r.spillOffset)
}

// ------------ clause: resolve liveness ------------ ()

func (fn *OOSFunc) ComputeLiveness() {
	ins := map[*Block]map[string]bool{}  // registers
	outs := map[*Block]map[string]bool{} // registers
	defs := map[*Block]map[string]int{}  // register -> def location
	uses := map[*Block]map[string]int{}  // register -> last use location
	for _, oosb := range fn.blocks {
		b := oosb.block
		ins[b] = map[string]bool{}
		outs[b] = map[string]bool{}
		defs[b] = map[string]int{}
		uses[b] = map[string]int{}
	}

	// collect defs and uses from instructions
	for _, oosb := range fn.blocks {
		b := oosb.block
		for _, i := range oosb.instrs {
			defed, useds := i.instr.ResolveLiveness()
			if defed != nil && defed.IsRegister() {
				defs[b][defed.val] = i.id
			}
			for _, used := range useds {
				if used.IsRegister() {
					uses[b][used.val] = i.id
				}
			}
		}
	}

	// iteratively compute ins and outs until convergence
	for {
		changed := false

		// in = use + out - def
		for _, oosb := range fn.blocks {
			b := oosb.block

			in := map[string]bool{}
			for reg := range uses[b] {
				if _, ok := defs[b][reg]; !ok {
					in[reg] = true
				}
			}
			for reg := range outs[b] {
				if _, ok := defs[b][reg]; !ok {
					in[reg] = true
				}
			}
			if !maps.Equal(in, ins[b]) {
				changed = true
				ins[b] = in
			}
		}

		// out = union(s in successors) in[s]
		for _, oosb := range fn.blocks {
			b := oosb.block
			out := map[string]bool{}
			for _, child := range b.children {
				for reg, _ := range ins[child] {
					out[reg] = true
				}
			}
			if !maps.Equal(out, outs[b]) {
				changed = true
				outs[b] = out
			}
		}

		if !changed {
			break
		}
	}

	// compute live intervals
	births := map[string]int{} // register -> location
	for _, arg := range fn.fn.args {
		births[arg.val] = -1
	}
	for _, oosb := range fn.blocks {
		b := oosb.block
		for reg, loc := range defs[b] {
			origLoc, ok := births[reg]
			if !ok || origLoc > loc {
				births[reg] = loc
			}
		}
	}
	deaths := map[string]int{} // register -> location
	for reg := range births {
		deaths[reg] = -1
	}
	for _, oosb := range fn.blocks {
		b := oosb.block
		for reg, loc := range uses[b] {
			origLoc, ok := deaths[reg]
			if !ok || origLoc < loc {
				deaths[reg] = loc
			}
		}
		for reg := range outs[b] {
			loc := oosb.end
			origLoc, ok := deaths[reg]
			if !ok || origLoc < loc {
				deaths[reg] = loc
			}
		}
	}

	registers := []*OOSRegister{}
	for reg, birth := range births {
		newReg := NewOOSRegister(reg, birth, deaths[reg], fn.fn.livens.LazyAcquireArmRegister())
		registers = append(registers, newReg)
	}
	// sort by ascending death
	slices.SortFunc(registers, func(a, b *OOSRegister) int {
		return a.end - b.end
	})

	fn.registers = registers
}

// ------------ clause: resolve liveness ------------

func (i *AssignInstr) ResolveLiveness() (*Value, []*Value) {
	defed, useds := i.src.ResolveLiveness()
	if defed != nil {
		panic("impossible: assigner has def")
	}
	return i.dst, useds
}

func (i *AllocaInstr) ResolveLiveness() (*Value, []*Value) {
	return nil, []*Value{}
}

func (i *LoadInstr) ResolveLiveness() (*Value, []*Value) {
	return nil, []*Value{i.src}
}

func (i *StoreInstr) ResolveLiveness() (*Value, []*Value) {
	return nil, []*Value{i.src, i.dst}
}

func (i *CallInstr) ResolveLiveness() (*Value, []*Value) {
	return nil, i.args
}

func (i *BitcastInstr) ResolveLiveness() (*Value, []*Value) {
	return nil, []*Value{i.src}
}

func (i *BinOpInstr) ResolveLiveness() (*Value, []*Value) {
	return nil, []*Value{i.op1, i.op2}
}

func (i *IcmpInstr) ResolveLiveness() (*Value, []*Value) {
	return nil, []*Value{i.op1, i.op2}
}

func (i *RetInstr) ResolveLiveness() (*Value, []*Value) {
	return nil, []*Value{i.val}
}

func (i *Br1Instr) ResolveLiveness() (*Value, []*Value) {
	return nil, []*Value{}
}

func (i *Br2Instr) ResolveLiveness() (*Value, []*Value) {
	return nil, []*Value{i.cond}
}

func (i *GetElementPtrInstr) ResolveLiveness() (*Value, []*Value) {
	return nil, []*Value{i.src}
}

func (i *PhiInstr) ResolveLiveness() (*Value, []*Value) {
	panic("phi instruction should not appear in out-of-ssa")
}

func (i *MovInstr) ResolveLiveness() (*Value, []*Value) {
	return i.dst, []*Value{i.src}
}
