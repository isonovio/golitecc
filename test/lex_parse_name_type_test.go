package test

import (
	"golite/compiler"
	"golite/context"
	"testing"
)

func Test_BinaryTree_LPNT(t *testing.T) {
	localPath := "../benchmarks/binarytree/binarytree.golite"
	var args *compiler.Args = &compiler.Args{localPath, false, false, true}
	status, err := compiler.Exec(args)
	if len(err) != 0 {
		t.Errorf("%s: expected 0 errors, got %d error(s)", localPath, len(err))
	}
	CheckCompilerHaltPhase(t, context.SYMBOL_RESOLVER, status)
}
