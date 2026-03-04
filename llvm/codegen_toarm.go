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
	entryRegion.AddInstr(arm.NewBinOpInstr(arm.SUB, arm.SP, arm.SP, arm.Literal(stackSize*8)))
	entryRegion.AddInstr(arm.NewStrInstr(arm.X29, arm.MemLocale(arm.SP, 0)))
	entryRegion.AddInstr(arm.NewStrInstr(arm.X30, arm.MemLocale(arm.SP, 1)))
	entryRegion.AddInstr(arm.NewMovInstr(arm.X29, arm.SP))

	for i, arg := range fn.args {
		oosReg := oosFn.registers[arg.val]
		if i < 8 {
			if oosReg.spillOffset != -1 {
				entryRegion.AddInstr(arm.NewStrInstr(arm.ArgRegisters[i], arm.MemLocale(arm.SP, 2+oosReg.spillOffset)))
			} else {
				entryRegion.AddInstr(arm.NewMovInstr(oosReg.physical, arm.ArgRegisters[i].ToArm()))
			}
		} else {
			entryRegion.AddInstr(arm.NewLdrInstr(arm.Scratch[0], arm.MemLocale(arm.SP, 2+stackSpill+stackCalleeSaved+i-8)))
			if oosReg.spillOffset != -1 {
				entryRegion.AddInstr(arm.NewStrInstr(arm.Scratch[0], arm.MemLocale(arm.SP, 2+oosReg.spillOffset)))
			} else {
				entryRegion.AddInstr(arm.NewMovInstr(oosReg.physical, arm.Scratch[0].ToArm()))
			}
		}
	}
	for i, reg := range calleeSaved {
		entryRegion.AddInstr(arm.NewStrInstr(reg, arm.MemLocale(arm.SP, 2+stackSpill+i)))
	}

	// ------------ exit ------------

	exitRegion := armFn.AddRegion(fmt.Sprintf("L_%s_exit", fn.id))
	exitRegion.AddInstr(arm.NewLdrInstr(arm.X29, arm.MemLocale(arm.SP, 0)))
	exitRegion.AddInstr(arm.NewLdrInstr(arm.X30, arm.MemLocale(arm.SP, 1)))
	for i, reg := range calleeSaved {
		exitRegion.AddInstr(arm.NewLdrInstr(reg, arm.MemLocale(arm.SP, 2+stackSpill+i)))
	}
	exitRegion.AddInstr(arm.NewBinOpInstr(arm.ADD, arm.SP, arm.SP, arm.Literal(stackSize*8)))
	exitRegion.AddInstr(arm.NewRetInstr())

	return armFn
}

// ------------ instructions ------------

func (i *AssignInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	return i.src.ResolveArm(fn.ValueToArmRegister(i.dst), fn)
}

func (i *AllocaInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	comment := arm.NewCommentInstr("Ignored " + i.ty.ToLLVM() + " since it is handled in preamble")
	return []arm.Instruction{comment}
}

func (i *LoadInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	// src := arm.MemLocale(fn.ValueToArmValue(i.src), 0)
	// mov := arm.NewMoveInstruction(dst)
	// return []arm.Instruction{mov}
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.ToLLVM()))
}

func (i *StoreInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	// mov := arm.NewMoveInstruction(fn.ValueToArmRegister(i.dst), fn.ValueToArmValue(i.src))
	// return []arm.Instruction{mov}
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.ToLLVM()))
}

func (i *CallInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	switch i.fn.GetBaseName() {
	case "malloc":

	case "free":

	case "printf":

	case "scanf":

	default:
		//Oh hey, not a c-func!
	}
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.fn.GetBaseName()))
}

func (i *BitcastInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.ToLLVM()))
}

func (i *BinOpInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	op1 := fn.ValueToArmValue(i.op1)
	op2 := fn.ValueToArmValue(i.op2)
	switch i.op {
	case "add":
		add := arm.NewAddInstruction(dst, op1, op2, i.ToLLVM(), false)
		return []arm.Instruction{add}
	case "sub":
		sub := arm.NewSubInstruction(dst, op1, op2, i.ToLLVM(), false)
		return []arm.Instruction{sub}
	case "mul":
		mul := arm.NewMulInstruction(dst, op1, op2, i.ToLLVM())
		return []arm.Instruction{mul}
	case "div", "sdiv":
		div := arm.NewDivInstruction(dst, op1, op2, i.ToLLVM())
		return []arm.Instruction{div}
	default:
		bin := arm.NewBinaryInstruction(dst, op1, op2, i.op, i.ToLLVM())
		return []arm.Instruction{bin}
	}
}

func (i *IcmpInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.ToLLVM()))
}

func (i *RetInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.ToLLVM()))
}

func (i *Br1Instr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	// br := arm.NewBranchDirectLabelInstructionDetailed(i.lb.ToLabel(), i.ToLLVM())
	// return []arm.Instruction{br}
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.ToLLVM()))
}

func (i *Br2Instr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	// cond := arm.NewConditionalBranchDirectLabelInstruction(i.lb1.ToLabel(), arm.ConvertToBranchCondition(i.cond.Val()))
	// br := arm.NewBranchDirectLabelInstruction(i.lb2.ToLabel())

	// //TODO implement me
	// return []arm.Instruction{cond, br}
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.ToLLVM()))
}

func (i *GetElementPtrInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.ToLLVM()))
}

func (i *PhiInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.ToLLVM()))
}

func (i *MovInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstr("Implement me "+i.ToLLVM()))
}
