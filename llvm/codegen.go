package llvm

import (
	"fmt"
	"golite/arm"
)

func (m *Module) CodeGen(filename string) *arm.Program {
	armProgram := arm.NewProgram(filename)

	for _, v := range m.GlobalVars {
		armProgram.AddGlobalVar(v.GlobalVarToArm())
	}

	for _, s := range m.StaticStrs {
		armProgram.AddStaticStr(s.ptr.GlobalVarToArm(), s.orig)
	}

	for _, fn := range m.InternFuncs {
		oosFn := fn.OutOfSSA()
		oosFn.ComputeLiveness()
		oosFn.AllocRegisters()
		fmt.Println(oosFn.String())

		oosFn.ToArm(armProgram)
	}

	return armProgram
}
