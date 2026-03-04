package llvm

import "fmt"

func (m *Module) CodeGen() {
	for _, fn := range m.InternFuncs {
		oosFn := fn.OutOfSSA()
		oosFn.ComputeLiveness()
		for _, rg := range oosFn.registers {
			fn.livens.Insert(rg.ToLivenessRegister())
		}
		fmt.Println(oosFn.String())
	}
}
