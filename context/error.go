package context

import "fmt"

type CompilerError struct {
	Line   int           // The line where the error occurred
	Column int           // The column where the error occurred
	Msg    string        // A user friendly message to display
	Phase  CompilerPhase // The phase of the compiler were the error was generated
}

func (err *CompilerError) String() string {
	return fmt.Sprintf("<%4d,%4d> %s error: %s", err.Line, err.Column, CompilerPhaseString(err.Phase), err.Msg)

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
