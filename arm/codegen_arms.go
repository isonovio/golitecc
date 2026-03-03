package arm

import (
	"fmt"
	"strings"
)

type Function struct {
	name         string
	segments     map[string][]Instruction
	segmentOrder []string
}

func NewFunction(name string) *Function {
	return &Function{
		name:         name,
		segments:     make(map[string][]Instruction),
		segmentOrder: make([]string, 0),
	}
}
func (fn *Function) AddSegment(name string) []Instruction {
	fn.segments[name] = make([]Instruction, 0)
	fn.segmentOrder = append(fn.segmentOrder, name)
	return fn.segments[name]
}
func (fn *Function) AddInstruction(i Instruction, segment string) {
	fn.segments[segment] = append(fn.segments[segment], i)
}
func (fn *Function) ToArm() string {
	sb := strings.Builder{}
	//Preamble
	sb.WriteString(fmt.Sprintf("\t.type %s %%function\n", fn.name))
	sb.WriteString(fmt.Sprintf("\t.global %s\n", fn.name))
	sb.WriteString("\t.p2align\t2\n")

	//Function Header - And Jump to init block
	sb.WriteString(fmt.Sprintf("%s:\n", fn.name))
	sb.WriteString(fmt.Sprintf("\tb .%s\n", fn.segmentOrder[0]))

	for _, segment := range fn.segmentOrder {
		sb.WriteString(fmt.Sprintf(".%s:\n", segment))
		for _, instruction := range fn.segments[segment] {
			sb.WriteString(fmt.Sprintf("\t%s\n", instruction))
		}
	}

	sb.WriteString(fmt.Sprintf("\t.size %s, (.-%s)\n", fn.name, fn.name))

	return sb.String()
}
func (fn *Function) String() string {
	return fmt.Sprintf("arm.Function{%s}", fn.name)
}

type GlobalVariable struct {
	Name string
}

func NewGlobalVariable(name string) *GlobalVariable {
	return &GlobalVariable{Name: name}
}
func (gv *GlobalVariable) String() string {
	return gv.Name
}
func (gv *GlobalVariable) ToArm() string {
	return gv.Name
}

type StaticString struct {
	value    string
	size     int
	callName string
}

func NewStaticString(value string, nameOffset int) *StaticString {
	return &StaticString{
		value:    value[1:len(value)-4] + "\"",
		size:     len(value[1 : len(value)-4]),
		callName: fmt.Sprintf(".FMTSTR%d", nameOffset),
	}
}
func (s *StaticString) String() string {
	return s.callName
}
func (s *StaticString) ToArm() string {
	sb := strings.Builder{}

	sb.WriteString(fmt.Sprintf("%s:\n", s.callName))
	sb.WriteString(fmt.Sprintf("\t.asciz\t%s\n", s.value))
	sb.WriteString(fmt.Sprintf("\t.size\t.PRINT, %d\n", s.size))
	return sb.String()
}

type Program struct {
	arch string

	functions       []*Function
	globalVariables []*GlobalVariable
	staticStrings   []*StaticString
}

func (p *Program) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewProgram() *Program {
	return &Program{
		arch:            "armv8-a",
		functions:       []*Function{},
		globalVariables: []*GlobalVariable{},
		staticStrings:   []*StaticString{},
	}
}

func (p *Program) AddFunction(function *Function) {
	p.functions = append(p.functions, function)
}

func (p *Program) AddGlobalVariable(globalVariable *GlobalVariable) {
	p.globalVariables = append(p.globalVariables, globalVariable)
}

func (p *Program) AddStaticString(staticString *StaticString) {
	p.staticStrings = append(p.staticStrings, staticString)
}

func (p *Program) GetStaticString() []*StaticString {
	return p.staticStrings
}

func (arm_p *Program) String() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf(".arch %s\n\n", arm_p.arch))

	// Globals
	for _, globa := range arm_p.globalVariables {
		sb.WriteString(fmt.Sprintf(".comm %s, 8, 8\t\t@ Allocation pointer for value in virtual memory\n", globa.Name))
	}
	sb.WriteString("@ End of Globals\n\n")

	// Text
	sb.WriteString(".text\n")
	for _, funcl := range arm_p.functions {
		sb.WriteString(funcl.String())
		sb.WriteString("\n")
	}

	sb.WriteString("@ Static Strings\n\n")
	for _, sstr := range arm_p.staticStrings {
		sb.WriteString(sstr.String())
	}
	return sb.String()
}
