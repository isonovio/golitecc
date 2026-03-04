package llvm

import (
	"golite/arm"
	"golite/liveness"
)

func (i *AllocaInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	return append(make([]arm.Instruction, 0), arm.NewCommentInstruction("Ignored "+i.ty.ToLLVM()+" since it is handled in preamble"))
}

func (i *AssignInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	lst := i.src.ResolveArm(livens)
	lst = append(lst, arm.NewMoveInstruction(livens.GetRegister(i.dst.Val()).Physical(), livens.GetRegister(i.src.ToLLVM()).ToArm()))
	return lst
}

func (i *BinOpInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	lst := make([]arm.Instruction, 0)
	switch i.op {
	case "add":
		return append(lst, arm.NewAddInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm(), i.ToLLVM(), false))
	case "sub":
		return append(lst, arm.NewSubInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm(), i.ToLLVM(), false))
	case "mul":
		return append(lst, arm.NewMulInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm(),
			i.ToLLVM()))
	case "div":
		return append(lst, arm.NewDivInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm(),
			i.ToLLVM()))
	case "sdiv":
		return append(lst, arm.NewDivInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm(),
			i.ToLLVM()))
	default:
		return append(lst, arm.NewBinaryInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm(),
			i.op, i.ToLLVM()))
	}
}

func (i *BitcastInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

func (i *Br1Instr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	return append(make([]arm.Instruction, 0),
		arm.NewBranchDirectLabelInstructionDetailed(i.lb.ToLabel(), i.ToLLVM()))
}

func (i *Br2Instr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewConditionalBranchDirectLabelInstruction(i.lb1.ToLabel(), arm.ConvertToBranchCondition(i.cond.Val())),
		arm.NewBranchDirectLabelInstruction(i.lb2.ToLabel()))
}

func (i *CallInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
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

func (i *GetElementPtrInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

func (i *IcmpInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	lst := make([]arm.Instruction, 0)
	lst = append(lst,
		arm.NewCommentInstruction("impliment "+i.ToLLVM()))
	//arm.NewCompareInstruction(arm.X0, i.op1.Val(), i.op2.val, true))
	return lst
}

func (fn *InternFunc) ToArm() *arm.Function {
	var arm_func = arm.NewFunction(fn.id, fn.GetStackPointerGrowthSize())

	//Add all entries to the function (maintaining at least some order)
	arm_func.AddSegment(fn.entryBlock.ToLabel())
	for _, block := range fn.blocks {
		if block != fn.entryBlock {
			arm_func.AddSegment(block.ToLabel())
		}
	}

	//Convert the instructions
	for _, block := range fn.blocks {
		var label = block.ToLabel()
		for _, i := range block.instrs {
			arm_func.AddInstruction(label, i.ResolveArm(fn.livens)...)
		}
	}

	if fn.retTy == VOID {
		arm_func.SetDefaultReturnInstruction()
	} else {
		arm_func.SetReturnInstruction(arm.NewReturnInstruction(arm.X0))
	}
	return arm_func
}

func (i *LoadInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	return append(make([]arm.Instruction, 0),
		arm.NewMoveInstruction(livens.GetRegister(i.src.Val()).Physical(),
			livens.GetRegister(i.src.Val()).ToArm()))
}

func (i *PhiInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

func (i *RetInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

// Assumes there esists in the liveness table the
func (i *StoreInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	return append(make([]arm.Instruction, 0),
		arm.NewMoveInstruction(livens.GetRegister(i.src.Val()).Physical(),
			livens.GetRegister(i.src.Val()).ToArm()))
}
