package llvm

import "fmt"

func (m *Module) CodeGen() {
	for _, fn := range m.InternFuncs {
		oosFn := fn.OutOfSSA()
		oosFn.ComputeLiveness()
		fmt.Println(oosFn.String())
	}
}
