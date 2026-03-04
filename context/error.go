package context

import "fmt"

type CompilerError struct {
	line  int           // The line where the error occurred
	col   int           // The column where the error occurred
	msg   string        // A user friendly message to display
	phase CompilerPhase // The phase of the compiler were the error was generated
}

func (err *CompilerError) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewCompilerError(line, col int, msg string, phase CompilerPhase) *CompilerError {
	return &CompilerError{
		line:  line,
		col:   col,
		msg:   msg,
		phase: phase,
	}
}
func (err *CompilerError) String() string {
	return fmt.Sprintf("<%4d,%4d> %s error: %s", err.line, err.col, CompilerPhaseString(err.phase), err.msg)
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
func (err *CompilerError) Line() int {
	return err.line
}
func (err *CompilerError) Col() int {
	return err.col
}
func (err *CompilerError) Msg() string {
	return err.msg
}
func (err *CompilerError) Phase() CompilerPhase {
	return err.phase
}
