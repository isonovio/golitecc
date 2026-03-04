package llvm

import (
	"maps"
)

type VarMap map[*Value]*Value // variable -> value
type PhiMap map[*Value]*PhiRegPair
type PhiRegPair struct {
	reg *Value // register for storing the phi
	phi Phi
}

func (fn *InternFunc) ToSSA() {
	outs := map[*Block]VarMap{}
	phis := map[*Block]PhiMap{}
	for _, b := range fn.blocks {
		outs[b] = VarMap{}
		phis[b] = PhiMap{}
	}

	for {
		changed := false

		for _, b := range fn.blocks {
			// get in
			cur := getInVars(fn, b, outs, phis)

			// scan for value updates
			for _, instr := range b.instrs {
				switch instr := instr.(type) {
				case *StoreInstr:
					if _, ok := cur[instr.dst]; ok {
						cur[instr.dst] = instr.src
					}
				default:
					continue
				}
			}

			// compare with old out
			if !maps.EqualFunc(outs[b], cur, ValueEqual) {
				changed = true
			}
			outs[b] = cur
		}

		if !changed {
			break
		}
	}

	// remove stack instructions
	allVars := map[*Block]VarMap{}
	for _, b := range fn.blocks {
		newInstrs := []Instruction{}

		// resolve SSA: block body
		vars := getInVars(fn, b, outs, phis)
		for _, instr := range b.instrs {
			if instr, ok := instr.ResolveSSA(nil, vars); ok {
				newInstrs = append(newInstrs, instr)
			}
		}
		b.instrs = newInstrs
		// resolve SSA: block terminator
		if instr, ok := b.terminator.ResolveSSA(nil, vars); ok {
			b.terminator = instr
		} else {
			panic("terminator not resolved")
		}

		allVars[b] = vars
	}

	// update registers in phi instructions
	for _, phiMap := range phis {
		for _, pair := range phiMap {
			for b, val := range pair.phi {
				if replace, ok := allVars[b][val]; ok {
					pair.phi[b] = replace
				}
			}
		}
	}

	// add phi instructions
	for _, b := range fn.blocks {
		newInstrs := []Instruction{}
		for _, pair := range phis[b] {
			phiInstr := NewPhiInstr(pair.phi)
			assignInstr := NewAssignInstr(pair.reg, phiInstr)
			newInstrs = append(newInstrs, assignInstr)
		}

		b.instrs = append(newInstrs, b.instrs...)
	}
}

func getInVars(fn *InternFunc, b *Block, outs map[*Block]VarMap, phis map[*Block]PhiMap) VarMap {
	in := VarMap{}
	if b.id == fn.GetEntryBlock().id {
		for _, v := range fn.localVars {
			in[v] = v.Type().(*Ptr).Deref().Default()
		}
	} else {
		// collect outs from parents
		inVars := map[*Value]Phi{}
		for _, p := range b.parents {
			for v, val := range outs[p] {
				if phi, ok := inVars[v]; ok {
					phi[p] = val
				} else {
					inVars[v] = Phi{p: val}
				}
			}
		}
		// resolve phi
		for v, phi := range inVars {
			if val, ok := phiAllSame(phi); ok {
				in[v] = val
			} else {
				inPhis := phis[b]
				if inPhi, ok := inPhis[v]; ok {
					inPhi.phi = phi
					in[v] = inPhi.reg
				} else {
					reg := fn.NewRegister(phiType(phi))
					inPhis[v] = &PhiRegPair{reg: reg, phi: phi}
					in[v] = reg
				}
			}
		}
	}
	return in
}

// ------------ ResolveSSA() helpers ------------

func (v *Value) replaceWith(vars VarMap) *Value {
	if v, ok := vars[v]; ok {
		return v
	}
	return v
}

// ------------ ResolveSSA() ------------

func (i *AssignInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	if dst != nil {
		panic("dst must be nil")
	}

	src, ok := i.src.ResolveSSA(i.dst, vars)
	if ok {
		i.src = src
		return i, true
	} else {
		return nil, false
	}
}

func (i *AllocaInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	return nil, false
}

func (i *LoadInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	// delete only if src is local var
	if _, ok := vars[i.src]; ok {
		vars[dst] = i.src.replaceWith(vars)
		return nil, false
		// return i, true
	} else {
		return i, true
	}
}

func (i *StoreInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	if dst != nil {
		panic("dst must be nil")
	}
	i.src = i.src.replaceWith(vars)

	// delete only if dst is local var
	if _, ok := vars[i.dst]; ok {
		vars[i.dst] = i.src
		return nil, false
	} else {
		return i, true
	}
}

func (i *CallInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	for idx, arg := range i.args {
		i.args[idx] = arg.replaceWith(vars)
	}
	return i, true
}

func (i *BitcastInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	i.src = i.src.replaceWith(vars)
	return i, true
}

func (i *BinOpInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	i.op1 = i.op1.replaceWith(vars)
	i.op2 = i.op2.replaceWith(vars)
	return i, true
}

func (i *IcmpInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	i.op1 = i.op1.replaceWith(vars)
	i.op2 = i.op2.replaceWith(vars)
	return i, true
}

func (i *RetInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	if dst != nil {
		panic("dst must be nil")
	}
	i.val = i.val.replaceWith(vars)

	return i, true
}

func (i *Br1Instr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	if dst != nil {
		panic("dst must be nil")
	}
	return i, true
}

func (i *Br2Instr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	if dst != nil {
		panic("dst must be nil")
	}
	i.cond = i.cond.replaceWith(vars)

	return i, true
}

func (i *GetElementPtrInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	i.src = i.src.replaceWith(vars)
	return i, true
}

func (i *PhiInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	return i, true
}

func (i *MovInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	panic("mov is a pseudo instruction")
}
