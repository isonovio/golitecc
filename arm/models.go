package arm

import (
	"fmt"
	"strings"
)

// ------------ program ------------

type Program struct {
	arch     string
	filename string

	globalVars map[string]*GlobalVar
	staticStrs map[string]*StaticStr
	funcs      map[string]*Function
}

func NewProgram(filename string) *Program {
	return &Program{
		arch:       "armv8-a",
		filename:   filename + ".s",
		globalVars: map[string]*GlobalVar{},
		staticStrs: map[string]*StaticStr{},
		funcs:      map[string]*Function{},
	}
}
func (p *Program) AddFunc(id string) *Function {
	fn := NewFunction(id)
	p.funcs[id] = fn
	return fn
}
func (p *Program) AddGlobalVar(id string) {
	v := NewGlobalVar(id)
	p.globalVars[id] = v
}
func (p *Program) AddStaticStr(id string, val string) {
	s := NewStaticString(id, val)
	p.staticStrs[id] = s
}
func (p *Program) GetStaticStr(id string) *StaticStr {
	return p.staticStrs[id]
}
func (p *Program) Filename() string {
	return p.filename
}
func (p *Program) ToArm() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "        .arch %s\n\n", p.arch)

	fmt.Fprintf(&sb, "// Global Variables:\n")
	for _, v := range p.globalVars {
		fmt.Fprintf(&sb, "%s\n", v.ToArm())
	}
	fmt.Fprintf(&sb, "\n")

	fmt.Fprintf(&sb, "// Static Strings:\n")
	for _, s := range p.staticStrs {
		fmt.Fprintf(&sb, "%s\n", s.ToArm())
	}
	fmt.Fprintf(&sb, "\n")

	fmt.Fprintf(&sb, "// Functions:\n")
	fmt.Fprintf(&sb, "        .text\n\n")
	for _, funcl := range p.funcs {
		sb.WriteString(funcl.ToArm())
		sb.WriteString("\n\n")
	}

	return sb.String()
}

// ------------ global var ------------

type GlobalVar struct {
	id string
}

func NewGlobalVar(id string) *GlobalVar {
	return &GlobalVar{id: id}
}
func (v *GlobalVar) ToArm() string {
	return fmt.Sprintf(".comm %s, 8, 8", v.id)
}

// ------------ static str ------------

type StaticStr struct {
	id   string
	val  string
	size int
}

func NewStaticString(id string, val string) *StaticStr {
	id = fmt.Sprintf(".%s", id)
	val, size := ToArmString(val)
	return &StaticStr{id: id, val: val, size: size}
}
func ToArmString(s string) (string, int) {
	s = strings.ReplaceAll(s, "\\n", "\n")
	s = strings.ReplaceAll(s, "%d", "%ld")
	len := len(s) + 1
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s, len
}
func (s *StaticStr) ToArm() string {
	sb := strings.Builder{}

	fmt.Fprintf(&sb, "%s:\n", s.id)
	fmt.Fprintf(&sb, "        .asciz \"%s\"\n", s.val)
	fmt.Fprintf(&sb, "        .size \"%s\", %d\n", s.id, s.size)
	return sb.String()
}
