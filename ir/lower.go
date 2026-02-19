package ir

import (
	"golite/ast"
	"golite/llvm"
	"golite/st"
)

type AstLowerer struct {
	st    st.SymbolTable
	prog  *llvm.Program
	fn    *llvm.InternFunc
	block *llvm.Block
}

func NewAstLowerer(sourceFilename string, targetTriple string, st st.SymbolTable) *AstLowerer {
	return &AstLowerer{
		st:    st,
		prog:  llvm.NewProgram(sourceFilename, targetTriple),
		fn:    nil,
		block: nil,
	}
}

func (l *AstLowerer) Exec(node ast.LLVMProvider) *llvm.Program {
	node.ResolveLLVM(l.st, l.prog)
	return l.prog
}
