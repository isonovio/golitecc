package llvm

import "golite/arm"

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
		var label string = block.ToLabel()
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
