package llvm

func (fn *InternFunc) FoldConstants() {
	for _, b := range fn.blocks {
		lookup := map[*Register]Value{}
		newInstrs := []Instruction{}
		for _, i := range b.instrs {
			instr, _ := i.ResolveConst(lookup)
			if instr != nil {
				newInstrs = append(newInstrs, instr)
			}
		}
		b.terminator, _ = b.terminator.ResolveConst(lookup)
		if b.terminator == nil {
			panic("terminator cannot be folded during optimization")
		}
		b.instrs = newInstrs
	}
}

// ------------ instructions ------------

func (i *AssignInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	dst, ok := i.dst.(*Register)
	if !ok {
		panic("at this stage, dst must be a register")
	}

	src, val := i.src.ResolveConst(lookup)
	if val != nil {
		lookup[dst] = val
		return nil, nil
	} else {
		instr := NewAssignInstr(dst, src)
		return instr, nil
	}
}

func (i *AllocaInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	panic("alloca instruction should not exist in this stage")
}

func (i *LoadInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	i.src, _ = i.src.ResolveConst(lookup)
	return i, nil
}

func (i *StoreInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	i.src, _ = i.src.ResolveConst(lookup)
	i.dst, _ = i.dst.ResolveConst(lookup)
	return i, nil
}

func (i *CallInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	for idx, arg := range i.args {
		i.args[idx], _ = arg.ResolveConst(lookup)
	}
	return i, nil
}

func (i *BitcastInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	i.src, _ = i.src.ResolveConst(lookup)
	return i, nil
}

func (i *BinOpInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	var isConst1, isConst2 bool
	i.op1, isConst1 = i.op1.ResolveConst(lookup)
	i.op2, isConst2 = i.op2.ResolveConst(lookup)
	if !isConst1 || !isConst2 {
		return i, nil
	}

	switch i.op {
	case "or":
		op1 := i.op1.(*I1Lit)
		op2 := i.op2.(*I1Lit)
		return nil, NewI1Lit(op1.val || op2.val)
	case "and":
		op1 := i.op1.(*I1Lit)
		op2 := i.op2.(*I1Lit)
		return nil, NewI1Lit(op1.val && op2.val)
	case "add":
		op1 := i.op1.(*I64Lit)
		op2 := i.op2.(*I64Lit)
		return nil, NewI64Lit(op1.val + op2.val)
	case "sub":
		op1 := i.op1.(*I64Lit)
		op2 := i.op2.(*I64Lit)
		return nil, NewI64Lit(op1.val - op2.val)
	case "mul":
		op1 := i.op1.(*I64Lit)
		op2 := i.op2.(*I64Lit)
		return nil, NewI64Lit(op1.val * op2.val)
	case "sdiv":
		op1 := i.op1.(*I64Lit)
		op2 := i.op2.(*I64Lit)
		return nil, NewI64Lit(op1.val / op2.val)
	default:
		panic("unknown binary operator")
	}
}

func (i *IcmpInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	var isConst1, isConst2 bool
	i.op1, isConst1 = i.op1.ResolveConst(lookup)
	i.op2, isConst2 = i.op2.ResolveConst(lookup)
	if !isConst1 || !isConst2 {
		return i, nil
	}

	switch i.op {
	case "eq":
		return nil, NewI1Lit(ValueEqual(i.op1, i.op2))
	case "ne":
		return nil, NewI1Lit(!ValueEqual(i.op1, i.op2))
	case "sgt":
		op1 := i.op1.(*I64Lit)
		op2 := i.op2.(*I64Lit)
		return nil, NewI1Lit(op1.val > op2.val)
	case "slt":
		op1 := i.op1.(*I64Lit)
		op2 := i.op2.(*I64Lit)
		return nil, NewI1Lit(op1.val < op2.val)
	case "sge":
		op1 := i.op1.(*I64Lit)
		op2 := i.op2.(*I64Lit)
		return nil, NewI1Lit(op1.val >= op2.val)
	case "sle":
		op1 := i.op1.(*I64Lit)
		op2 := i.op2.(*I64Lit)
		return nil, NewI1Lit(op1.val <= op2.val)
	default:
		panic("unknown icmp operator")
	}
}

func (i *RetInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	i.val, _ = i.val.ResolveConst(lookup)
	return i, nil
}

func (i *Br1Instr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	return i, nil
}

func (i *Br2Instr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	i.cond, _ = i.cond.ResolveConst(lookup)
	return i, nil
}

func (i *GetElementPtrInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	i.src, _ = i.src.ResolveConst(lookup)
	return i, nil
}

func (i *PhiInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	for b, val := range i.phi {
		i.phi[b], _ = val.ResolveConst(lookup)
	}
	return i, nil
}

func (i *MovInstr) ResolveConst(lookup map[*Register]Value) (Instruction, Value) {
	panic("pseudo instruction should not exist in this stage")
}

// ------------ values ------------

func (v *Register) ResolveConst(lookup map[*Register]Value) (Value, bool) {
	val, ok := lookup[v]
	if ok {
		return val, true
	} else {
		return v, false
	}
}

func (v *GlobalVar) ResolveConst(lookup map[*Register]Value) (Value, bool) {
	return v, false
}

func (v *LocalVar) ResolveConst(lookup map[*Register]Value) (Value, bool) {
	return v, false
}

func (v *I64Lit) ResolveConst(lookup map[*Register]Value) (Value, bool) {
	return v, true
}

func (v *I32Lit) ResolveConst(lookup map[*Register]Value) (Value, bool) {
	return v, true
}

func (v *I8Lit) ResolveConst(lookup map[*Register]Value) (Value, bool) {
	return v, true
}

func (v *I1Lit) ResolveConst(lookup map[*Register]Value) (Value, bool) {
	return v, true
}

func (v *VoidVal) ResolveConst(lookup map[*Register]Value) (Value, bool) {
	return v, true
}

func (v *PtrLit) ResolveConst(lookup map[*Register]Value) (Value, bool) {
	return v, true
}

func (v *StrLit) ResolveConst(lookup map[*Register]Value) (Value, bool) {
	return v, true
}
