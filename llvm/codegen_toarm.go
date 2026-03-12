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
	entryRegion.AddInstr(arm.NewBinOpInstr(arm.SUB, arm.SP, arm.SP, arm.NewImmOffset(stackSize)))
	entryRegion.AddInstr(arm.NewStrInstr(arm.X29, arm.NewMemLocale(arm.SP, 0)))
	entryRegion.AddInstr(arm.NewStrInstr(arm.X30, arm.NewMemLocale(arm.SP, 1)))
	entryRegion.AddInstr(arm.NewMovInstr(arm.X29, arm.SP))

	for i, arg := range fn.args {
		var src arm.Register
		if i < 8 {
			src = arm.ArgRegisters[i]
		} else {
			src = arm.Scratch[0]
			locale := arm.NewMemLocale(arm.SP, 2+stackSpill+stackCalleeSaved+i-8)
			entryRegion.AddInstr(arm.NewLdrInstr(src, locale))
		}

		oosReg := oosFn.registers[arg.id]
		if oosReg.spillOffset != -1 {
			locale := arm.NewMemLocale(arm.SP, 2+oosReg.spillOffset)
			entryRegion.AddInstr(arm.NewStrInstr(src, locale))
		} else {
			entryRegion.AddInstr(arm.NewMovInstr(oosReg.physical, src))
		}
	}

	for i, reg := range calleeSaved {
		locale := arm.NewMemLocale(arm.SP, 2+stackSpill+i)
		entryRegion.AddInstr(arm.NewStrInstr(reg, locale))
	}

	// ------------ body ------------

	for _, b := range oosFn.blocks {
		blockRegion := armFn.AddRegion(fmt.Sprintf(".L%d_%s", b.block.id, fn.id))
		iter := NewOOSBlockInstrIterator(b)
		for iter.HasNext() {
			i := iter.Next()

			blockRegion.AddInstr(arm.NewCommentInstr(i.instr.ToLLVM()))
			i.instr.ResolveArm(arm.Scratch[0], oosFn, armProg, blockRegion)
		}
	}

	// ------------ exit ------------

	exitRegion := armFn.AddRegion(fmt.Sprintf(".Lexit_%s", fn.id))
	exitRegion.AddInstr(arm.NewLdrInstr(arm.X29, arm.NewMemLocale(arm.SP, 0)))
	exitRegion.AddInstr(arm.NewLdrInstr(arm.X30, arm.NewMemLocale(arm.SP, 1)))
	for i, reg := range calleeSaved {
		locale := arm.NewMemLocale(arm.SP, 2+stackSpill+i)
		exitRegion.AddInstr(arm.NewLdrInstr(reg, locale))
	}
	exitRegion.AddInstr(arm.NewBinOpInstr(arm.ADD, arm.SP, arm.SP, arm.NewImmOffset(stackSize)))
	exitRegion.AddInstr(arm.NewRetInstr())

	return armFn
}

// ------------ instructions ------------

func (i *AssignInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	dstReg, ok := i.dst.(*Register)
	if !ok {
		panic("lvalue must be a register")
	}

	scratch = dstReg.ResolveArmWriteDst(scratch, fn)
	srcVal, ok := i.src.ResolveArm(scratch, fn, p, rg)
	if !ok {
		panic("rvalue does not exist")
	}

	dstReg.ResolveArmWrite(srcVal, arm.Scratch[1], fn, p, rg)
	return nil, false
}

func (i *AllocaInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	panic("alloca instructions should not exist at this phase")
}

func (i *LoadInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	srcVal := i.src.ResolveArm(scratch, fn, p, rg)
	rg.AddInstr(arm.NewLdrInstr(scratch, arm.NewMemLocale(srcVal, 0)))
	return scratch, true
}

func (i *StoreInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	srcVal := i.src.ResolveArm(scratch, fn, p, rg)
	src, ok := srcVal.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(scratch, srcVal))
		src = scratch
	}
	dstVal := i.dst.ResolveArm(arm.Scratch[1], fn, p, rg)
	rg.AddInstr(arm.NewStrInstr(src, arm.NewMemLocale(dstVal, 0)))
	return nil, false
}

func (i *CallInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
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
		rg.AddInstr(arm.NewBinOpInstr(arm.SUB, arm.SP, arm.SP, arm.NewImmOffset(stackSize)))
	}

	for idx, reg := range callerSaved {
		rg.AddInstr(arm.NewStrInstr(reg, arm.NewMemLocale(arm.SP, stackArgs+idx)))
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
			rg.AddInstr(arm.NewMovInstr(argDst, argSrc))
		}
		if idx >= 8 {
			rg.AddInstr(arm.NewStrInstr(argDst, arm.NewMemLocale(arm.SP, idx-8)))
		}
	}

	// call
	rg.AddInstr(arm.NewBlInstr(i.fn.GetId()))

	// exit
	if i.fn.GetReturnType() != VOID {
		rg.AddInstr(arm.NewMovInstr(arm.Scratch[1], arm.X0))
	}
	for idx, reg := range callerSaved {
		rg.AddInstr(arm.NewLdrInstr(reg, arm.NewMemLocale(arm.SP, stackArgs+idx)))
	}
	rg.AddInstr(arm.NewBinOpInstr(arm.ADD, arm.SP, arm.SP, arm.NewImmOffset(stackSize)))

	// set return value
	if i.fn.GetReturnType() != VOID {
		rg.AddInstr(arm.NewMovInstr(scratch, arm.Scratch[1]))
	}
	return scratch, true
}

func (i *BitcastInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	srcVal := i.src.ResolveArm(scratch, fn, p, rg)

	src, ok := srcVal.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(scratch, srcVal))
		src = scratch
	}
	return src, true
}

func (i *BinOpInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	op1Val := i.op1.ResolveArm(scratch, fn, p, rg)
	op1, ok := op1Val.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(scratch, op1Val))
		op1 = scratch
	}

	op2 := i.op2.ResolveArm(arm.Scratch[1], fn, p, rg)
	// some ops expect op2 also be register
	op, allowImm := BinOpToArm(i.op)
	if _, ok := op2.(arm.Register); !ok && !allowImm {
		rg.AddInstr(arm.NewMovInstr(arm.Scratch[1], op2))
		op2 = arm.Scratch[1]
	}

	rg.AddInstr(arm.NewBinOpInstr(op, scratch, op1, op2))
	return scratch, true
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

func (i *IcmpInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	iop1Val := i.op1.ResolveArm(scratch, fn, p, rg)
	op1, ok := iop1Val.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(scratch, iop1Val))
		op1 = scratch
	}

	iop2 := i.op2.ResolveArm(arm.Scratch[1], fn, p, rg)

	rg.AddInstr(arm.NewCmpInstr(op1, iop2))

	cond := IcmpOpToArmCond(i.op)
	rg.AddInstr(arm.NewCsetInstr(scratch, cond))

	return scratch, true
}

func IcmpOpToArmCond(op string) arm.Cond {
	switch op {
	case "eq":
		return arm.EQ
	case "ne":
		return arm.NE
	case "sgt":
		return arm.GT
	case "slt":
		return arm.LT
	case "sge":
		return arm.GE
	case "sle":
		return arm.LE
	default:
		panic(fmt.Sprintf("invalid icmp operator: %s", op))
	}
}

func (i *RetInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	if i.val.Ty() != VOID {
		val := i.val.ResolveArm(scratch, fn, p, rg)
		rg.AddInstr(arm.NewMovInstr(arm.X0, val))
	}

	label := fmt.Sprintf(".Lexit_%s", fn.fn.id)
	rg.AddInstr(arm.NewBInstr(label))

	return nil, false
}

func (i *Br1Instr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	label := fmt.Sprintf(".L%d_%s", i.lb.id, fn.fn.id)
	rg.AddInstr(arm.NewBInstr(label))
	return nil, false
}

func (i *Br2Instr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	prevInstr, ok := rg.PrevInstr()
	if !ok {
		panic("br has no previous instruction")
	}
	cond, ok := prevInstr.GetResult()
	if !ok {
		panic(fmt.Sprintf("br's previous instruction has no result: %s", prevInstr.ToArm()))
	}

	thenLabel := fmt.Sprintf(".L%d_%s", i.lb1.id, fn.fn.id)
	rg.AddInstr(arm.NewCbnzInstr(cond, thenLabel))

	elseLabel := fmt.Sprintf(".L%d_%s", i.lb2.id, fn.fn.id)
	rg.AddInstr(arm.NewBInstr(elseLabel))

	return nil, false
}

func (i *GetElementPtrInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	srcVal := i.src.ResolveArm(scratch, fn, p, rg)
	src, ok := srcVal.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(scratch, srcVal))
		src = scratch
	}
	if i.offset != 0 {
		rg.AddInstr(arm.NewBinOpInstr(arm.ADD, scratch, src, arm.NewImmOffset(i.offset)))
		src = scratch
	}

	return src, true
}

func (i *PhiInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	panic("phi instruction should not exist at this phase")
}

func (i *MovInstr) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) (arm.Value, bool) {
	scratch = i.dst.ResolveArmWriteDst(scratch, fn)
	srcVal := i.src.ResolveArm(scratch, fn, p, rg)
	i.dst.ResolveArmWrite(srcVal, arm.Scratch[1], fn, p, rg)
	return nil, false
}

// ------------ values ------------

func (v *Register) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	oosReg := fn.registers[v.id]
	if oosReg.spillOffset == -1 {
		return oosReg.physical
	} else {
		rg.AddInstr(arm.NewLdrInstr(scratch, arm.NewMemLocale(arm.SP, 2+oosReg.spillOffset)))
		return scratch
	}
}

// returns a register to save the value that will be written into the register
func (v *Register) ResolveArmWriteDst(scratch arm.Register, fn *OOSFunc) arm.Register {
	oosReg := fn.registers[v.id]
	if oosReg.spillOffset == -1 {
		return oosReg.physical
	} else {
		return scratch
	}
}

// write value into the register
func (v *Register) ResolveArmWrite(val arm.Value, scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	oosReg := fn.registers[v.id]
	if oosReg.spillOffset == -1 {
		if val != oosReg.physical {
			rg.AddInstr(arm.NewMovInstr(oosReg.physical, val))
		}
	} else {
		src, ok := val.(arm.Register)
		if !ok {
			rg.AddInstr(arm.NewMovInstr(scratch, val))
			src = scratch
		}
		rg.AddInstr(arm.NewStrInstr(src, arm.NewMemLocale(arm.SP, 2+oosReg.spillOffset)))
	}
}

func (v *GlobalVar) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	armVar := p.GetGlobalDef(v.id)
	rg.AddInstr(arm.NewAdrpInstr(scratch, armVar))
	rg.AddInstr(arm.NewBinOpInstr(arm.ADD, scratch, scratch, arm.NewLo12(armVar)))
	return scratch
}

func (v *LocalVar) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	panic("local variables should not exist in arm")
}

func (v *I64Lit) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	if v.val <= arm.IMM_MAX {
		return arm.NewImm(v.val)
	} else {
		lower16 := v.val & 0xFFFF
		upper16 := (v.val >> 16) & 0xFFFF
		rg.AddInstr(arm.NewMovzInstr(scratch, arm.NewImm(upper16)))
		rg.AddInstr(arm.NewLslInstr(scratch, scratch, arm.NewImm(16)))
		rg.AddInstr(arm.NewMovkInstr(scratch, arm.NewImm(lower16)))
		return scratch
	}
}

func (v *I32Lit) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	if v.val <= arm.IMM_MAX {
		return arm.NewImm(v.val)
	} else {
		lower16 := v.val & 0xFFFF
		upper16 := (v.val >> 16) & 0xFFFF
		rg.AddInstr(arm.NewMovzInstr(scratch, arm.NewImm(upper16)))
		rg.AddInstr(arm.NewLslInstr(scratch, scratch, arm.NewImm(16)))
		rg.AddInstr(arm.NewMovkInstr(scratch, arm.NewImm(lower16)))
		return scratch
	}
}

func (v *I8Lit) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	return arm.NewImm(v.val)
}

func (v *I1Lit) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	if v.val {
		return arm.NewImm(1)
	} else {
		return arm.NewImm(0)
	}

}

func (v *VoidVal) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	panic("cannot resolve void value")
}

func (v *PtrLit) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	if v.val != "null" {
		panic("cannot translate none null iterals")
	}
	return arm.NewImm(0)
}

func (v *StrLit) ResolveArm(scratch arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	panic("cannot translate string literal")
}
