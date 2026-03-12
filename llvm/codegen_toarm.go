package llvm

import (
	"fmt"
	"golite/arm"
)

// ------------ function ------------

func (oosFn *OOSFunc) ToArm(armProg *arm.Program) *arm.Function {
	fn := oosFn.fn
	armFn := armProg.AddFunc(fn.id)

	// ------------ entry ------------

	entryRegion := armFn.AddRegion(fmt.Sprintf(".Lentry_%s", fn.id))

	stackArgs := 0
	if len(fn.args) > 8 {
		stackArgs = len(fn.args) - 8
	}
	if stackArgs%2 != 0 {
		stackArgs++
	}

	calleeSaved := []arm.Register{}
	for _, reg := range arm.CalleeSaved {
		if _, ok := oosFn.usedRegs[reg]; ok {
			calleeSaved = append(calleeSaved, reg)
		}
	}
	stackCalleeSaved := len(calleeSaved)
	if stackCalleeSaved%2 != 0 {
		stackCalleeSaved++
	}

	stackSpill := oosFn.spill
	if stackSpill%2 != 0 {
		stackSpill++
	}

	stackSize := stackCalleeSaved + stackSpill + 2
	entryRegion.AddInstr(arm.NewBinOpInstr(arm.SUB, arm.SP, arm.SP, arm.NewImmOffset(stackSize), ""))
	entryRegion.AddInstr(arm.NewStrInstr(arm.X29, arm.NewMemLocale(arm.SP, 0), ""))
	entryRegion.AddInstr(arm.NewStrInstr(arm.X30, arm.NewMemLocale(arm.SP, 1), ""))
	entryRegion.AddInstr(arm.NewMovInstr(arm.X29, arm.SP, ""))

	//if len(fn.args) > 0 {
	//	loadVariablesForFunction(fn.args[0], fn.args[1:], entryRegion, 0, oosFn, stackSpill, stackCalleeSaved)
	//}
	for i, arg := range fn.args {
		var src arm.Register
		if i < 8 {
			src = arm.ArgRegisters[i]
		} else {
			src = arm.Scratch[0]
			entryRegion.AddInstr(
				arm.NewLdrInstr(src,
					arm.NewMemLocale(arm.SP, 2+stackSpill+stackCalleeSaved+i-8), ""))
		}

		oosReg := oosFn.registers[arg.id]
		if oosReg.spillOffset != -1 {
			entryRegion.AddInstr(arm.NewStrInstr(src, arm.NewMemLocale(arm.SP, 2+oosReg.spillOffset), oosReg.String()))
		} else {
			entryRegion.AddInstr(arm.NewMovInstr(oosReg.physical, src, arg.id))
		}
	}

	for i, reg := range calleeSaved {
		entryRegion.AddInstr(arm.NewStrInstr(reg, arm.NewMemLocale(arm.SP, 2+stackSpill+i), ""))
	}

	// ------------ body ------------

	for _, b := range oosFn.blocks {
		blockRegion := armFn.AddRegion(fmt.Sprintf(".L%d_%s", b.block.id, fn.id))
		iter := NewOOSBlockInstrIterator(b)
		for iter.HasNext() {
			i := iter.Next()

			i.instr.ResolveArm(arm.Scratch[0], oosFn, armProg, blockRegion)
		}
	}

	// ------------ exit ------------

	exitRegion := armFn.AddRegion(fmt.Sprintf(".Lexit_%s", fn.id))
	exitRegion.AddInstr(arm.NewLdrInstr(arm.X29, arm.NewMemLocale(arm.SP, 0), ""))
	exitRegion.AddInstr(arm.NewLdrInstr(arm.X30, arm.NewMemLocale(arm.SP, 1), ""))
	for i, reg := range calleeSaved {
		exitRegion.AddInstr(arm.NewLdrInstr(reg, arm.NewMemLocale(arm.SP, 2+stackSpill+i), reg.Val()))
	}
	exitRegion.AddInstr(arm.NewBinOpInstr(arm.ADD, arm.SP, arm.SP, arm.NewImmOffset(stackSize), ""))
	exitRegion.AddInstr(arm.NewRetInstr())

	return armFn
}

func loadVariablesForFunction(current *Register, args []*Register, region *arm.Region, index int, oosFn *OOSFunc, stackSpill int, stackCalleeSaved int) {
	var src arm.Register

	if index < 8 {
		src = arm.ArgRegisters[index]
	} else {
		src = arm.Scratch[0]
		region.AddInstr(
			arm.NewLdrInstr(src,
				arm.NewMemLocale(arm.SP, 2+stackSpill+stackCalleeSaved+index-8), ""))
	}

	oosReg := oosFn.registers[current.id]
	if Contains(args, oosReg) {
		next := oosFn.registers[args[0].id]
		args = args[1:]
		if oosReg.spillOffset != -1 {
			region.AddInstr(arm.NewStrInstr(src, arm.NewMemLocale(arm.SP, 2+oosReg.spillOffset), oosReg.String()))
		} else {
			region.AddInstr(arm.NewStrInstr(arm.Scratch[0], src, oosReg.String()))
			region.AddInstr(arm.NewStrInstr(arm.Scratch[1], oosReg.physical, oosReg.String()))
			region.AddInstr(arm.NewMovInstr(oosReg.physical, arm.Scratch[0], current.id))
			region.AddInstr(arm.NewMovInstr(next.physical, arm.Scratch[1], current.id))
		}
	} else {
		if oosReg.spillOffset != -1 {
			region.AddInstr(arm.NewStrInstr(src, arm.NewMemLocale(arm.SP, 2+oosReg.spillOffset), oosReg.String()))
		} else {
			region.AddInstr(arm.NewMovInstr(oosReg.physical, src, current.id))
		}
	}
	if len(args) > 0 {
		loadVariablesForFunction(args[0], args[1:], region, index+1, oosFn, stackSpill, stackCalleeSaved)
	}
}

// ------------ instructions ------------

func (i *AssignInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	// dst = scratch
	dstVal := i.dst.ResolveArm(dst, fn, p, rg)
	dstReg, ok := dstVal.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(dst, dstVal, i.ToLLVM()))
		dstReg = dst
	}
	i.src.ResolveArm(dstReg, fn, p, rg)
}

func (i *AllocaInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("alloca instructions should not exist at this phase")
}

func (i *LoadInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	// dst = assignee
	src := i.src.ResolveArm(dst, fn, p, rg)
	rg.AddInstr(arm.NewLdrInstr(dst, arm.NewMemLocale(src, 0), i.ToLLVM()))
}

func (i *StoreInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	// dst = scratch
	isrc := i.src.ResolveArm(dst, fn, p, rg)
	src, ok := isrc.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(dst, isrc, i.ToLLVM()))
		src = dst
	}
	idst := i.dst.ResolveArm(arm.Scratch[1], fn, p, rg)
	rg.AddInstr(arm.NewStrInstr(src, arm.NewMemLocale(idst, 0), i.ToLLVM()))
}

func (i *CallInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	// entry
	callerSaved := []arm.Register{}
	for _, reg := range arm.CallerSaved {
		if _, ok := fn.usedRegs[reg]; ok {
			callerSaved = append(callerSaved, reg)
		}
	}
	stackCallerSaved := len(callerSaved)
	if stackCallerSaved%2 != 0 {
		stackCallerSaved++
	}

	stackArgs := 0
	if len(i.args) > 8 {
		stackArgs = len(i.args) - 8
	}
	if stackArgs%2 != 0 {
		stackArgs++
	}

	stackSize := stackCallerSaved + stackArgs
	if stackSize > 0 {
		rg.AddInstr(arm.NewBinOpInstr(arm.SUB, arm.SP, arm.SP, arm.NewImmOffset(stackSize), i.ToLLVM()))
	}

	for idx, reg := range callerSaved {
		rg.AddInstr(arm.NewStrInstr(reg, arm.NewMemLocale(arm.SP, stackArgs+idx), i.ToLLVM()))
	}

	for idx, arg := range i.args {
		var argDst arm.Register
		if idx < 8 {
			argDst = arm.ArgRegisters[idx]
		} else {
			argDst = arm.Scratch[1]
		}
		argSrc := arg.ResolveArm(argDst, fn, p, rg)
		if argSrc != argDst {
			rg.AddInstr(arm.NewMovInstr(argDst, argSrc, i.ToLLVM()))
		}
		if idx >= 8 {
			rg.AddInstr(arm.NewStrInstr(argDst, arm.NewMemLocale(arm.SP, idx-8), i.ToLLVM()))
		}
	}

	// call
	rg.AddInstr(arm.NewBlInstr(i.fn.GetId()))

	// exit
	if i.fn.GetReturnType() != VOID {
		rg.AddInstr(arm.NewMovInstr(arm.Scratch[1], arm.X0, i.ToLLVM()))
	}
	for idx, reg := range callerSaved {
		rg.AddInstr(arm.NewLdrInstr(reg, arm.NewMemLocale(arm.SP, stackArgs+idx), i.ToLLVM()))
	}
	if i.fn.GetReturnType() != VOID {
		rg.AddInstr(arm.NewMovInstr(dst, arm.Scratch[1], i.ToLLVM()))
	}
	rg.AddInstr(arm.NewBinOpInstr(arm.ADD, arm.SP, arm.SP, arm.NewImmOffset(stackSize), i.ToLLVM()))
}

func (i *BitcastInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	op1 := i.src.ResolveArm(dst, fn, p, rg)

	_, ok := op1.(arm.Register)
	if !ok {
		panic("Cannot assign a malloced value to a literal")
	}
	rg.AddInstr(arm.NewMovInstr(dst, op1, i.ToLLVM()))
}

func (i *BinOpInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	op1Val := i.op1.ResolveArm(dst, fn, p, rg)
	op2 := i.op2.ResolveArm(arm.Scratch[1], fn, p, rg)

	op1, ok := op1Val.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(dst, op1Val, i.ToLLVM()))
		op1 = dst
	}

	// some ops expect op2 also be register
	op, allowImm := BinOpToArm(i.op)
	if _, ok := op2.(arm.Register); !ok && !allowImm {
		rg.AddInstr(arm.NewMovInstr(arm.Scratch[1], op2, i.ToLLVM()))
		op2 = arm.Scratch[1]
	}

	rg.AddInstr(arm.NewBinOpInstr(op, dst, op1, op2, i.ToLLVM()))
	if op == arm.ORR {
		rg.AddIcmpCondition(fn.ReverseRegisterLookup(dst).name, arm.CNE)
	}
}

// returns OP + whether allow imms
func BinOpToArm(op string) (arm.BinOp, bool) {
	switch op {
	case "add":
		return arm.ADD, true
	case "sub":
		return arm.SUB, true
	case "mul":
		return arm.MUL, false
	case "sdiv":
		return arm.SDIV, false
	case "and":
		return arm.AND, true
	case "or":
		return arm.ORR, true
	case "xor":
		return arm.EOR, true
	default:
		panic(fmt.Sprintf("unknown binary operator: %s", op))
	}
}

func IcmpToArm(op string) (arm.Cond, bool) {
	switch op {
	case "eq":
		return arm.EQ, true
	case "ne":
		return arm.NE, true
	case "sgt":
		return arm.GT, true
	case "slt":
		return arm.LT, true
	case "sge":
		return arm.GE, true
	case "sle":
		return arm.LE, true
	default:
		panic("invalid operator '" + op + "'")
	}
}

func (i *IcmpInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	iop1Val := i.op1.ResolveArm(dst, fn, p, rg)
	iop2 := i.op2.ResolveArm(dst, fn, p, rg)
	iop, ok := IcmpToArm(i.op)
	if !ok {
		panic("invalid Icmp operator")
	}

	op1, ok := iop1Val.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(dst, iop1Val, i.ToLLVM()))
		op1 = dst
	}
	rg.AddInstr(arm.NewCmpInstr(op1, iop2))
	rg.AddInstr(arm.NewCsetInstr(dst, iop, i.ToLLVM()))

	rg.AddIcmpCondition(fn.ReverseRegisterLookup(dst).name, iop)
}

func (i *RetInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	var ival arm.Value
	switch i.val.Ty().(type) {
	case *VoidType:
		ival = arm.X30
	default:
		ival = i.val.ResolveArm(dst, fn, p, rg)
	}
	rg.AddInstr(arm.NewMovInstr(arm.X0, ival, i.ToLLVM()))
	rg.AddInstr(arm.NewBInstr(fmt.Sprintf(".Lexit_%s", fn.fn.id)))
}

func (i *Br1Instr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	rg.AddInstr(arm.NewBlInstr(i.ArmBranchLabel() + fn.fn.GetId()))
}

func (i *Br2Instr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	//brCond := rg.GetIcmpCondition(i.cond.Val())
	thenLabel := i.ArmBranchLabelLb1() + fn.fn.GetId()
	elseLabel := i.ArmBranchLabelLb2() + fn.fn.GetId()
	//if brCond == arm.CNE {
	rg.AddInstr(
		arm.NewCbnzInstr(
			fn.RegisterLookup(
				arm.StripHeaderFromLlvmRegister(i.cond.Val())).physical, thenLabel))
	//} else if brCond == arm.CE {
	//	rg.AddInstr(arm.NewCbnzInstr(fn.RegisterLookup(
	//		arm.StripHeaderFromLlvmRegister(i.cond.Val())).physical, thenLabel))
	//} else {
	//	rg.AddInstr(arm.NewBCondInstr(brCond, thenLabel))
	//}
	rg.AddInstr(arm.NewBlInstr(elseLabel))
}

func (i *GetElementPtrInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	srcVal := i.src.ResolveArm(dst, fn, p, rg)
	src, ok := srcVal.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(dst, srcVal, i.ToLLVM()))
		src = dst
	}
	if i.offset != 0 {
		rg.AddInstr(arm.NewBinOpInstr(arm.ADD, dst, src, arm.NewImmOffset(i.offset), i.ToLLVM()))
	} else if src != dst {
		rg.AddInstr(arm.NewMovInstr(dst, src, i.ToLLVM()))
	}

}

func (i *PhiInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("phi instruction should not exist at this phase")
}

func (i *MovInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	srcVal := i.src.ResolveArm(dst, fn, p, rg)
	dstVal := i.dst.ResolveArm(arm.Scratch[1], fn, p, rg)

	op1, ok := srcVal.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(dst, srcVal, i.ToLLVM()))
		op1 = dst
	}

	// some ops expect op2 also be register
	if _, ok := dstVal.(arm.Register); !ok {
		rg.AddInstr(arm.NewMovInstr(arm.Scratch[1], dstVal, i.ToLLVM()))
		dst = arm.Scratch[1]
	}
	if dst != op1 {
		rg.AddInstr(arm.NewMovInstr(dst, op1, i.ToLLVM()))
	}

	if dv, ok := dstVal.(arm.Register); dv != dst && ok {
		rg.AddInstr(arm.NewMovInstr(dv, dst, i.ToLLVM()))
	}
}

// ------------ values ------------

func (v *Register) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	oosReg := fn.registers[v.id]
	if oosReg.spillOffset == -1 {
		return oosReg.physical
	} else {
		rg.AddInstr(arm.NewLdrInstr(dst, arm.NewMemLocale(arm.SP, 2+oosReg.spillOffset), v.Val()))
		return dst
	}
}

func (v *GlobalVar) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	armVar := p.GetGlobalDef(v.id)
	rg.AddInstr(arm.NewAdrpInstr(dst, armVar))
	rg.AddInstr(arm.NewBinOpInstr(arm.ADD, dst, dst, arm.NewLo12(armVar), v.Val()))
	return dst
}

func (v *LocalVar) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	panic("local variables should not exist in arm")
}

func (v *I64Lit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	return arm.NewImm(v.val)
}

func (v *I32Lit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	return arm.NewImm(v.val)
}

func (v *I8Lit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	return arm.NewImm(v.val)
}

func (v *I1Lit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	if v.val {
		return arm.NewImm(1)
	} else {
		return arm.NewImm(0)
	}

}

func (v *VoidVal) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	panic("cannot resolve void value")
}

func (v *PtrLit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	if v.val != "null" {
		panic("cannot translate none null iterals")
	}
	return arm.NewImm(0)
}

func (v *StrLit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	panic("cannot translate string literal")
}
