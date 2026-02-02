package context

import (
	"fmt"
)

type CompilerPhase int

const (
	LEXER CompilerPhase = iota
	PARSER
)

type CompilerError struct {
	Line   int           // The line where the error occurred
	Column int           // The column where the error occurred
	Msg    string        // A user friendly message to display
	Phase  CompilerPhase // The phase of the compiler were the error was generated
}

func (err *CompilerError) String() string {
	switch err.Phase {
	case LEXER:
		return fmt.Sprintf("<%4d,%4d> lexer error: %s", err.Line, err.Column, err.Msg)
	case PARSER:
		return fmt.Sprintf("<%4d,%4d> parser error: %s", err.Line, err.Column, err.Msg)
	}
	panic("Invalid phase found")
}
func HasErrors(errs []*CompilerError) bool {
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Println(e)
		}
		return true
	}
	return false
}
