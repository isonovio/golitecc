package ir

import (
	"golite/ast"
	"golite/llvm"
	"golite/st"
)

type AstLowerer struct {
	st    st.SymbolTable
	prog  *llvm.Module
	fn    *llvm.InternFunc
	block *llvm.Block
}

func NewAstLowerer(sourceFilename string, targetTriple string, st st.SymbolTable) *AstLowerer {
	return &AstLowerer{
		st:    st,
		prog:  llvm.NewModule(sourceFilename, targetTriple),
		fn:    nil,
		block: nil,
	}
}

func (l *AstLowerer) Exec(node ast.LLVMProvider) *llvm.Module {
	node.ResolveLLVM(l.st, l.prog)
	return l.prog
}
