package test

import (
	"golite/compiler"
	"golite/context"
	"testing"
)

var fmtPath string = "../benchmarks/bad/1.golite"

func TestBadOne_CorrectFailure(t *testing.T) {
	var args *compiler.Args = compiler.NewArgs(fmtPath, false, false, false)
	status, err := compiler.Exec(args)
	if len(err) != 2 {
		t.Errorf("%s: expected 2 errors, got %d error(s)", fmtPath, len(err))
	}
	CheckCompilerHaltPhase(t, context.PARSER, status)
	CheckErrorPhases(t, err, context.PARSER)
}

func TestBadOne_CorrectErrorPoints(t *testing.T) {
	var args *compiler.Args = compiler.NewArgs(fmtPath, false, false, false)
	_, err := compiler.Exec(args)
	CheckErrorPlacement(t, err[0], 5, 8)
	CheckErrorPlacement(t, err[0], 5, 9)

}
