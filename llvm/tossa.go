package llvm

func (m *Module) ToSSA() {
	for _, fn := range m.InternFuncs {
		fn.RemoveCriticalEdges()
		fn.LinearizeBlocks()
		fn.ToSSA()
	}
}
