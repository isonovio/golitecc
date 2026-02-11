package test

import (
	"fmt"
	"golite/compiler"
	"golite/context"
	"testing"
)

var fmtPathBad string = "../test/bad/%d.golite"

func TestBadOne_CorrectFailure(t *testing.T) {
	local_path := fmt.Sprintf(fmtPathBad, 1)
	var args *compiler.Args = compiler.NewArgs(local_path, false, false, false)
	status, err := compiler.Exec(args)
	if len(err) != 2 {
		t.Errorf("%s: expected 2 errors, got %d error(s)", local_path, len(err))
	}
	CheckCompilerHaltPhase(t, context.PARSER, status)
	CheckErrorPhases(t, err, context.PARSER)
}

func TestBadOne_CorrectErrorPoints(t *testing.T) {
	local_path := fmt.Sprintf(fmtPathBad, 1)
	var args *compiler.Args = compiler.NewArgs(local_path, false, false, false)
	_, err := compiler.Exec(args)
	CheckErrorPlacement(t, err[0], 5, 8)
	CheckErrorPlacement(t, err[0], 5, 9)
}

func TestBadTwo_CorrectFailure(t *testing.T) {
	local_path := fmt.Sprintf(fmtPathBad, 2)
	var args *compiler.Args = compiler.NewArgs(local_path, false, false, false)
	status, err := compiler.Exec(args)
	if len(err) != 1 {
		t.Errorf("%s: expected 1 errors, got %d error(s)", local_path, len(err))
	}
	CheckCompilerHaltPhase(t, context.PARSER, status)
	CheckErrorPhases(t, err, context.PARSER)
}

func TestBadTwo_CorrectErrorPoints(t *testing.T) {
	local_path := fmt.Sprintf(fmtPathBad, 2)
	var args *compiler.Args = compiler.NewArgs(local_path, false, false, false)
	_, err := compiler.Exec(args)
	CheckErrorPlacement(t, err[0], 4, 0)
}

func TestBadThree_CorrectFailure(t *testing.T) {
	local_path := fmt.Sprintf(fmtPathBad, 3)
	var args *compiler.Args = compiler.NewArgs(local_path, false, false, false)
	status, err := compiler.Exec(args)
	if len(err) != 3 {
		t.Errorf("%s: expected 3 errors, got %d error(s)", local_path, len(err))
	}
	CheckCompilerHaltPhase(t, context.PARSER, status)
	CheckErrorPhases(t, err, context.PARSER)
}

func TestBadThree_CorrectErrorPoints(t *testing.T) {
	local_path := fmt.Sprintf(fmtPathBad, 3)
	var args *compiler.Args = compiler.NewArgs(local_path, false, false, false)
	_, err := compiler.Exec(args)
	CheckErrorPlacement(t, err[0], 3, 5)
	CheckErrorPlacement(t, err[1], 5, 6)
	CheckErrorPlacement(t, err[2], 10, 5)
}

func TestBadFailsOnName_CorrectFailure(t *testing.T) {
	local_path := fmt.Sprintf("../test/bad/%s.golite", "fails_on_name")
	var args *compiler.Args = compiler.NewArgs(local_path, false, false, false)
	status, err := compiler.Exec(args)
	if len(err) != 0 {
		t.Errorf("%s: expected 0 errors, got %d error(s)", local_path, len(err))
	}
	CheckCompilerHaltPhase(t, context.NAME_CHECK, status)
}
