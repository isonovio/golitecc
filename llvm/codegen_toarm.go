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

	entryRegion := armFn.AddRegion(fmt.Sprintf("L_%s_entry", fn.id))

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

	stackSize := stackArgs + stackCalleeSaved + stackSpill + 2
	entryRegion.AddInstr(arm.NewBinOpInstr(arm.SUB, arm.SP, arm.SP, arm.NewOffsetLit(stackSize)))
	entryRegion.AddInstr(arm.NewStrInstr(arm.X29, arm.NewMemLocale(arm.SP, 0)))
	entryRegion.AddInstr(arm.NewStrInstr(arm.X30, arm.NewMemLocale(arm.SP, 1)))
	entryRegion.AddInstr(arm.NewMovInstr(arm.X29, arm.SP))

	for i, arg := range fn.args {
		oosReg := oosFn.registers[arg.id]
		if i < 8 {
			if oosReg.spillOffset != -1 {
				entryRegion.AddInstr(arm.NewStrInstr(arm.ArgRegisters[i], arm.NewMemLocale(arm.SP, 2+oosReg.spillOffset)))
			} else {
				entryRegion.AddInstr(arm.NewMovInstr(oosReg.physical, arm.ArgRegisters[i]))
			}
		} else {
			entryRegion.AddInstr(arm.NewLdrInstr(arm.Scratch[0], arm.NewMemLocale(arm.SP, 2+stackSpill+stackCalleeSaved+i-8)))
			if oosReg.spillOffset != -1 {
				entryRegion.AddInstr(arm.NewStrInstr(arm.Scratch[0], arm.NewMemLocale(arm.SP, 2+oosReg.spillOffset)))
			} else {
				entryRegion.AddInstr(arm.NewMovInstr(oosReg.physical, arm.Scratch[0]))
			}
		}
	}
	for i, reg := range calleeSaved {
		entryRegion.AddInstr(arm.NewStrInstr(reg, arm.NewMemLocale(arm.SP, 2+stackSpill+i)))
	}

	// ------------ exit ------------

	exitRegion := armFn.AddRegion(fmt.Sprintf("L_%s_exit", fn.id))
	exitRegion.AddInstr(arm.NewLdrInstr(arm.X29, arm.NewMemLocale(arm.SP, 0)))
	exitRegion.AddInstr(arm.NewLdrInstr(arm.X30, arm.NewMemLocale(arm.SP, 1)))
	for i, reg := range calleeSaved {
		exitRegion.AddInstr(arm.NewLdrInstr(reg, arm.NewMemLocale(arm.SP, 2+stackSpill+i)))
	}
	exitRegion.AddInstr(arm.NewBinOpInstr(arm.ADD, arm.SP, arm.SP, arm.NewOffsetLit(stackSize)))
	exitRegion.AddInstr(arm.NewRetInstr())

	return armFn
}

// ------------ instructions ------------

func (i *AssignInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	// dst = scratch
	idst := i.dst.ResolveArm(dst, fn, p, rg).(arm.Register)
	i.src.ResolveArm(idst, fn, p, rg)
}

func (i *AllocaInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("alloc instructions should not exist at this phase")
}

func (i *LoadInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	// dst = assignee
	src := i.src.ResolveArm(dst, fn, p, rg)
	rg.AddInstr(arm.NewLdrInstr(dst, src))
}

func (i *StoreInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	// dst = scratch
	isrc := i.src.ResolveArm(dst, fn, p, rg)
	src, ok := isrc.(arm.Register)
	if !ok {
		rg.AddInstr(arm.NewMovInstr(dst, isrc))
		src = dst
	}
	idst := i.dst.ResolveArm(arm.Scratch[1], fn, p, rg)
	rg.AddInstr(arm.NewStrInstr(src, idst))
}

func (i *CallInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("not implemented")

}

func (i *BitcastInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("not implemented")
}

func (i *BinOpInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	op1 := i.op1.ResolveArm(dst, fn, p, rg)
	op2 := i.op2.ResolveArm(arm.Scratch[1], fn, p, rg)
	op := BinOpToArm(i.op)
	rg.AddInstr(arm.NewBinOpInstr(op, dst, op1, op2))
}

func BinOpToArm(op string) arm.BinOp {
	switch op {
	case "add":
		return arm.AND
	case "sub":
		return arm.SUB
	case "mul":
		return arm.MUL
	case "sdiv":
		return arm.SDIV
	case "and":
		return arm.AND
	case "or":
		return arm.ORR
	default:
		panic("unknown binary operator")
	}
}

func (i *IcmpInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("not implemented")
}

func (i *RetInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("not implemented")
}

func (i *Br1Instr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("not implemented")
}

func (i *Br2Instr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("not implemented")
}

func (i *GetElementPtrInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("not implemented")
}

func (i *PhiInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("phi instruction should not exist at this phase")
}

func (i *MovInstr) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) {
	panic("not implemented")
}
