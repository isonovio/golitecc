package test

import (
	"fmt"
	"golite/compiler"
	"golite/context"
	"testing"
)

var fmtPathGood string = "../test/good/%s.golite"

func TestGoodTwo_CorrectFailure(t *testing.T) {
	local_path := fmt.Sprintf(fmtPathGood, "simple")
	var args *compiler.Args = &compiler.Args{local_path, false, false, false}
	status, err := compiler.Exec(args)
	if len(err) != 0 {
		t.Errorf("%s: expected 0 errors, got %d error(s)", local_path, len(err))
	}
	CheckCompilerHaltPhase(t, context.SYMBOL_RESOLVER, status)
}

//
//func TestGood_Scoped_CorrectFailure(t *testing.T) {
//	local_path := fmt.Sprintf(fmtPathGood, "scoped")
//	var args *compiler.Args = compiler.Args(local_path, false, false, false)
//	status, err := compiler.Exec(args)
//	if len(err) != 0 {
//		t.Errorf("%s: expected 0 errors, got %d error(s)", local_path, len(err))
//	}
//	CheckCompilerHaltPhase(t, context.NONE, status)
//}
