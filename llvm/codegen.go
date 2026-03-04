package llvm

import "fmt"

func (m *Module) CodeGen() {
	for _, fn := range m.InternFuncs {
		oosFn := fn.OutOfSSA()
		fmt.Println(oosFn.ShowInstrs())
	}
}
