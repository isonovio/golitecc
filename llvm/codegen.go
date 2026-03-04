package llvm

import (
	"fmt"
	"golite/arm"
)

func (m *Module) CodeGen(filename string) *arm.Program {
	armProgram := arm.NewProgram(filename)

	for _, glovalVar := range m.GlobalVars {
		if glovalVar.Val() != "@_scan" {
			armProgram.AddGlobalVariable(arm.NewGlobalVariable(glovalVar.Val()))
		}
	}

	for _, staticString := range m.StaticStrs {
		armStaticStr := arm.NewStaticString(staticString.CString(), m.LivenessStack.GetNextStaticStringPostfix())
		m.LivenessStack.AddStaticString(armStaticStr)
		armProgram.AddStaticString(armStaticStr)
	}

	for _, fn := range m.InternFuncs {
		oosFn := fn.OutOfSSA()
		oosFn.ComputeLiveness()
		oosFn.AllocRegisters()
		//for _, rg := range oosFn.registers {
		//	fn.livens.Insert(rg.ToLivenessRegister())
		//}
		fmt.Println(oosFn.String())
		armFn := oosFn.ToArm()
		armProgram.AddFunction(armFn)
	}

	return armProgram
}
