package arm

import (
	"fmt"
	"strings"
)

type Program struct {
	arch     string
	filename string

	globalVars           map[string]*GlobalVar
	staticStrs           map[string]*StaticStr
	staticStrsReflection map[string]*StaticStr
	funcs                map[string]*Function
}

func NewProgram(filename string) *Program {
	return &Program{
		arch:                 "armv8-a",
		filename:             filename + ".s",
		globalVars:           map[string]*GlobalVar{},
		staticStrs:           map[string]*StaticStr{},
		staticStrsReflection: map[string]*StaticStr{},
		funcs:                map[string]*Function{},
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
func (p *Program) GetGlobalDef(id string) GlobalDef {
	if v, ok := p.globalVars[id]; ok {
		return v
	} else if s, ok := p.staticStrs[id]; ok {
		return s
	} else if s, ok := p.staticStrsReflection[id]; ok {
		return s
	} else {
		panic("cannot find global definition")
	}
}
func (p *Program) AddStaticStr(id string, val string) {
	s := NewStaticString(id, val)
	set := false
	for idx, valx := range p.staticStrs {
		if valx.val == s.val {
			p.staticStrsReflection[id] = p.staticStrs[idx]
			set = true
		}
	}
	if !set {
		p.staticStrs[id] = s
	}
}
func (p *Program) GetStaticStr(id string) *StaticStr {
	if sstr, ok := p.staticStrs[id]; ok {
		return sstr
	}

	return p.staticStrsReflection[id]
}
func (p *Program) Filename() string {
	return p.filename
}
func (p *Program) ToArm() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "        .arch %s\n\n", p.arch)

	fmt.Fprintf(&sb, "// Global Variables:\n")
	for _, v := range p.globalVars {
		fmt.Fprintf(&sb, "%s\n", v.Declare())
	}
	fmt.Fprintf(&sb, "\n")

	fmt.Fprintf(&sb, "// Static Strings:\n")
	for _, s := range p.staticStrs {
		fmt.Fprintf(&sb, "%s\n", s.Declare())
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
