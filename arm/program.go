package arm

import (
	"fmt"
	"strings"
)

type Program struct {
	arch     string
	filename string

	funcs      []*Function
	globalVars []*GlobalVar
	staticStrs []*StaticStr
}

func (p *Program) String() string {
	//TODO implement me
	panic("implement me")
}

func NewProgram(filename string) *Program {
	return &Program{
		arch:       "armv8-a",
		filename:   filename + ".s",
		funcs:      []*Function{},
		globalVars: []*GlobalVar{},
		staticStrs: []*StaticStr{},
	}
}

func (p *Program) AddFunction(function *Function) {
	p.funcs = append(p.funcs, function)
}
func (p *Program) AddGlobalVar(globalVariable *GlobalVar) {
	p.globalVars = append(p.globalVars, globalVariable)
}

func (p *Program) AddStaticStr(staticString *StaticStr) {
	p.staticStrs = append(p.staticStrs, staticString)
}

func (p *Program) GetStaticString() []*StaticStr {
	return p.staticStrs
}

func (p *Program) OutputFilename() string {
	return p.filename
}

func (arm_p *Program) ToArm() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, ".arch %s\n\n", arm_p.arch)

	// Globals
	sb.WriteString("@ Global Variables:\n\n")
	for _, v := range arm_p.globalVars {
		fmt.Fprintf(&sb, ".comm %s, 8, 8\t\t@ Allocation pointer for value in virtual memory\n", v.name)
	}

	// Text
	sb.WriteString(".text\n")
	for _, funcl := range arm_p.funcs {
		sb.WriteString(funcl.ToArm())
		sb.WriteString("\n")
	}

	sb.WriteString("@ Static Strings\n\n")
	for _, sstr := range arm_p.staticStrs {
		sb.WriteString(sstr.ToArm())
		sb.WriteString("\n")
	}
	return sb.String()
}
