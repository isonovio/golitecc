package arm

import (
	"fmt"
	"strings"
)

type Value interface {
	Val() string
}

type GlobalDef interface {
	Value
	Id() string
}

// ------------ immediate values ------------

type Imm struct {
	val int
}

func NewImm(val int) *Imm {
	return &Imm{val: val}
}
func NewImmOffset(val int) *Imm {
	return &Imm{val: val * 8}
}
func (i *Imm) Val() string {
	return fmt.Sprintf("#%d", i.val)
}

const IMM_MAX = 4095

// ------------ register ------------

func (r Register) Val() string {
	return string(r)
}

// ------------ mem locale ------------

type MemLocale struct {
	base   Value
	offset int
}

func NewMemLocale(base Value, offset int) *MemLocale {
	return &MemLocale{base: base, offset: offset}
}

func (v *MemLocale) Val() string {
	if v.offset == 0 {
		return fmt.Sprintf("[%s]", v.base.Val())
	} else {
		return fmt.Sprintf("[%s, %s]", v.base.Val(), NewImmOffset(v.offset).Val())
	}
}

// ------------ lo12 ------------

type Lo12 struct {
	base Value
}

func NewLo12(base Value) *Lo12 {
	return &Lo12{base: base}
}
func (v *Lo12) Val() string {
	return fmt.Sprintf(":lo12:%s", v.base.Val())
}

// ------------ global var ------------

type GlobalVar struct {
	id string
}

func NewGlobalVar(id string) *GlobalVar {
	return &GlobalVar{id: id}
}
func (v *GlobalVar) Val() string {
	return v.id
}
func (v *GlobalVar) Id() string {
	return v.id
}
func (v *GlobalVar) Declare() string {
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
func (s *StaticStr) Val() string {
	return s.id
}
func (s *StaticStr) Id() string {
	return s.id
}
func (s *StaticStr) Declare() string {
	sb := strings.Builder{}

	fmt.Fprintf(&sb, "%s:\n", s.id)
	fmt.Fprintf(&sb, "        .asciz \"%s\"\n", s.val)
	fmt.Fprintf(&sb, "        .size \"%s\", %d\n", s.id, s.size)
	return sb.String()
}
