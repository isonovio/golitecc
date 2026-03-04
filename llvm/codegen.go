package llvm

import (
	"fmt"
	"golite/arm"
)

func (m *Module) CodeGen(filename string) *arm.Program {
	armProgram := arm.NewProgram(filename)

	for _, staticString := range m.StaticStrs {
		armStaticStr := arm.NewStaticString(staticString.CString(), m.LivenessStack.GetNextStaticStringPostfix())
		m.LivenessStack.AddStaticString(armStaticStr)
		armProgram.AddStaticString(armStaticStr)
	}

	for _, fn := range m.InternFuncs {
		oosFn := fn.OutOfSSA()
		oosFn.ComputeLiveness()
		oosFn.AllocRegisters()
		fmt.Println(oosFn.String())
		armFn := oosFn.ToArm()
		armProgram.AddFunction(armFn)
	}

	return armProgram
}
