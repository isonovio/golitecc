package llvm

import (
	"fmt"
)

// ------------ accessor ------------

// for literals, registers, local vars, global vars
type Accessor interface {
	Clause
	GetType() Type
}

// ------------ accessor: literal ------------

type Literal struct {
	ty    Type
	value string
}

func NewLiteral(ty Type, value string) *Literal {
	return &Literal{ty: ty, value: value}
}
func (l *Literal) ToLLVM() string {
	return l.value
}
func (l *Literal) GetType() Type {
	return l.ty
}

// ------------ accessor: register ------------

type Register struct {
	id string
	ty Type
}

func NewRegister(id string, ty Type) *Register {
	return &Register{id: id, ty: ty}
}
func (r *Register) ToLLVM() string {
	return fmt.Sprintf("%%.%s", r.id)
}
func (r *Register) GetType() Type {
	return r.ty
}

// ------------ accessor: global var ------------

type GlobalVar struct {
	id  string
	ptr *Ptr
}

func NewGlobalVar(id string, ty Type) *GlobalVar {
	return &GlobalVar{id: id, ptr: NewPtrType(ty)}
}
func (g *GlobalVar) ToLLVM() string {
	return fmt.Sprintf("@%s", g.id)
}
func (g *GlobalVar) GetType() Type {
	return g.ptr
}

// ------------ accessor: local var ------------

type LocalVar struct {
	id  string
	ptr *Ptr
}

func NewLocalVar(id string, ty Type) *LocalVar {
	return &LocalVar{id: id, ptr: NewPtrType(ty)}
}
func (l *LocalVar) ToLLVM() string {
	return fmt.Sprintf("%%%s", l.id)
}
func (l *LocalVar) GetType() Type {
	return l.ptr
}

// ------------ accessor: static string ------------

type StaticStr struct {
	id   int
	cstr string
	len  int
	ty   Type
}

func NewStaticStr(id int, str string) *StaticStr {
	cstr, cstrLen := ToCString(str)
	return &StaticStr{id: id, cstr: cstr, len: cstrLen, ty: NewPtrType(I8)}
}
func (s *StaticStr) ToLLVM() string {
	return fmt.Sprintf("@.str.%d", s.id)
}
func (s *StaticStr) GetType() Type {
	return s.ty
}
