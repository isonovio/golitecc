package llvm

import (
	"golite/arm"
)

// ------------ function ------------

func (oosFn *OOSFunc) ToArm() *arm.Function {
	fn := oosFn.fn
	var armFn = arm.NewFunction(fn.id, fn.GetStackPointerGrowthSize())

	//Add all entries to the function (maintaining at least some order)
	armFn.AddSegment(fn.entryBlock.ToLabel())
	for _, block := range fn.blocks {
		if block != fn.entryBlock {
			armFn.AddSegment(block.ToLabel())
		}
	}

	//Convert the instructions
	for _, block := range fn.blocks {
		var label string = block.ToLabel()
		for _, i := range block.instrs {
			armFn.AddInstruction(label, i.ResolveArm(arm.X0, oosFn)...)
		}
	}

	if fn.retTy == VOID {
		armFn.SetDefaultReturnInstruction()
	} else {
		armFn.SetReturnInstruction(arm.NewReturnInstruction(arm.X0))
	}

	return armFn
}

// ------------ instructions ------------

func (i *AssignInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	return i.src.ResolveArm(fn.ValueToArmRegister(i.dst), fn)
}

func (i *AllocaInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	comment := arm.NewCommentInstruction("Ignored " + i.ty.ToLLVM() + " since it is handled in preamble")
	return []arm.Instruction{comment}
}

func (i *LoadInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	mov := arm.NewMoveInstruction(dst, fn.ValueToArmValue(i.src))
	return []arm.Instruction{mov}
}

func (i *StoreInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	// mov := arm.NewMoveInstruction(fn.ValueToArmRegister(i.dst), fn.ValueToArmValue(i.src))
	// return []arm.Instruction{mov}
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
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
		arm.NewCommentInstruction("Implement me "+i.fn.GetBaseName()))
}

func (i *BitcastInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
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
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

func (i *RetInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

func (i *Br1Instr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	br := arm.NewBranchDirectLabelInstructionDetailed(i.lb.ToLabel(), i.ToLLVM())
	return []arm.Instruction{br}
}

func (i *Br2Instr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	cond := arm.NewConditionalBranchDirectLabelInstruction(i.lb1.ToLabel(), arm.ConvertToBranchCondition(i.cond.Val()))
	br := arm.NewBranchDirectLabelInstruction(i.lb2.ToLabel())

	//TODO implement me
	return []arm.Instruction{cond, br}
}

func (i *GetElementPtrInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

func (i *PhiInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

func (i *MovInstr) ResolveArm(dst arm.Register, fn *OOSFunc) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}
