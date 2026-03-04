package arm

import (
	"fmt"
	"strconv"
	"strings"
)

type Function struct {
	name                 string
	segments             map[string][]Instruction
	segmentOrder         []string
	preambleInstructions []Instruction
	epilogueInstructions []Instruction
	returnInstruction    Instruction
}

func NewFunction(name string, stackPointerOffset int) *Function {
	preambleInstructions := make([]Instruction, 0)
	//We always alloca space on the sp in case we need it (at the start) but we may not ever use it.  This is a good
	// Optimization point for the future.
	preambleInstructions = append(preambleInstructions,
		NewCommentInstruction("We are always allocating space on the stack pointer, in case we need it in the future."),
		NewSubInstruction(SP, SP, strconv.Itoa(stackPointerOffset), "", false))
	preambleInstructions = append(preambleInstructions,
		NewCommentInstruction("We further allocate space for the current sp and fp, in preparation of copying the current stack pointer into sp."),
		NewSubInstruction(SP, SP, strconv.Itoa(16), "", false),
		NewStorePairInstruction(X29, X30,
			fmt.Sprintf("Storing x29 and x30 before engaging the function")),
		NewMoveInstructionDetailed(X29, SP, "Aligning the frame pointer with the current function"))

	epilogueInstructions := make([]Instruction, 0)
	epilogueInstructions = append(epilogueInstructions,
		NewCommentInstruction("Done to restore the stack pointer at the end of the function."),
		NewLoadPairInstruction(X29, X30, "Loading old stack pointer and frame pointer back off the stack."),
		NewAddInstruction(SP, SP, strconv.Itoa(stackPointerOffset), "", false))
	return &Function{
		name:                 name,
		segments:             make(map[string][]Instruction),
		segmentOrder:         make([]string, 0),
		preambleInstructions: preambleInstructions,
		epilogueInstructions: epilogueInstructions,
		returnInstruction:    nil,
	}
}
func (fn *Function) AddSegment(name string) []Instruction {
	fn.segments[name] = make([]Instruction, 0)
	fn.segmentOrder = append(fn.segmentOrder, name)
	return fn.segments[name]
}
func (fn *Function) AddInstruction(segment string, i ...Instruction) {
	fn.segments[segment] = append(fn.segments[segment], i...)
}
func (fn *Function) SetReturnInstruction(ret Instruction) {
	fn.returnInstruction = ret
}
func (fn *Function) SetDefaultReturnInstruction() {
	fn.returnInstruction = NewDefaultReturnInstruction()
}
func (fn *Function) ToArm() string {
	if fn.returnInstruction == nil {
		panic("No returnInstruction was set for " + fn.name + ".  Instead of doing inference, you must explicitly fix this." +
			"Use SetDefaultReturnInstruction() to set this function with a return VOID.")
	}
	sb := strings.Builder{}
	//Preamble
	sb.WriteString(fmt.Sprintf("\t.type %s %%function\n", fn.name))
	sb.WriteString(fmt.Sprintf("\t.global %s\n", fn.name))
	sb.WriteString("\t.p2align\t2\n")

	//Function Header - And Jump to init block
	sb.WriteString(fmt.Sprintf("%s:\n", fn.name))
	for _, preamble := range fn.preambleInstructions {
		sb.WriteString("\t" + preamble.ToArm() + "\n")
	}
	sb.WriteString(fmt.Sprintf("\tb .%s\n", fn.segmentOrder[0]))

	for _, segment := range fn.segmentOrder {
		sb.WriteString(fmt.Sprintf(".%s:\n", segment))
		for _, instruction := range fn.segments[segment] {
			sb.WriteString(fmt.Sprintf("\t%s\n", instruction.ToArm()))
		}
	}

	for _, epilogue := range fn.epilogueInstructions {
		sb.WriteString("\t" + epilogue.ToArm() + "\n")
	}

	sb.WriteString(fmt.Sprintf("\t.size %s, (.-%s)\n", fn.name, fn.name))

	return sb.String()
}
func (fn *Function) String() string {
	return fmt.Sprintf("arm.Function{%s}", fn.name)
}

type GlobalVar struct {
	name string
}

func NewGlobalVariable(name string) *GlobalVar {
	return &GlobalVar{name: name}
}
func (gv *GlobalVar) String() string {
	return gv.name
}
func (gv *GlobalVar) ToArm() string {
	return gv.name
}

type StaticStr struct {
	value    string
	size     int
	callName string
}

func NewStaticString(value string, nameOffset int) *StaticStr {
	return &StaticStr{
		value:    value[1:len(value)-4] + "\"",
		size:     len(value[1 : len(value)-4]),
		callName: fmt.Sprintf(".FMTSTR%d", nameOffset),
	}
}
func (s *StaticStr) String() string {
	return s.callName
}
func (s *StaticStr) ToArm() string {
	sb := strings.Builder{}

	sb.WriteString(fmt.Sprintf("%s:\n", s.callName))
	sb.WriteString(fmt.Sprintf("\t.asciz\t%s\n", s.value))
	sb.WriteString(fmt.Sprintf("\t.size\t.PRINT, %d\n", s.size))
	return sb.String()
}

func (s *StaticStr) LoadOffset(i int) string {
	return fmt.Sprintf(":lo%d:%s", i, s.callName)
}
