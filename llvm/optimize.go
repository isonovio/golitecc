package llvm

func (m *Module) Optimize() {
	for _, fn := range m.InternFuncs {
		fn.FoldConstants()
	}
}
