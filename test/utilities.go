package test

import (
	"golite/context"
	"testing"
)

func CheckCompilerHaltPhase(t *testing.T, expectedPhase context.CompilerPhase, actualPhase context.CompilerPhase) {
	if actualPhase != expectedPhase {
		t.Errorf("Compiler halted in the incorrect phase, expected %s got %s",
			context.CompilerPhaseString(expectedPhase), context.CompilerPhaseString(actualPhase))
	}
}

func CheckErrorPlacement(t *testing.T, err *context.CompilerError, expectedLine int, expectedColumn int) {
	if err.Line() != expectedLine && err.Col() != expectedColumn {
		t.Errorf("Error misplaced, expected line:column %d:%d got %d:%d", expectedLine, expectedLine, err.Line(), err.Col())
	}
}

func CheckErrorPhase(t *testing.T, err *context.CompilerError, expectedPhase context.CompilerPhase) {
	if err.Phase() != expectedPhase {
		t.Errorf("Error occurred in the wrong phase, expected %s got %s",
			context.CompilerPhaseString(expectedPhase), context.CompilerPhaseString(err.Phase()))
	}
}

func CheckErrorPhases(t *testing.T, err []*context.CompilerError, expectedPhase context.CompilerPhase) {
	for _, erro := range err {
		CheckErrorPhase(t, erro, expectedPhase)
	}
}
