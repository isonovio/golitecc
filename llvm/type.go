package llvm

import "fmt"

// ------------ type ------------

type Type interface {
	Clause
	ByteSize() int
	Default() *Literal
}

// ------------ type: fundamental ------------

type I64Type struct{}

var I64 = &I64Type{}

func (*I64Type) ToLLVM() string {
	return "i64"
}
func (*I64Type) ByteSize() int {
	return 8
}
func (*I64Type) Default() *Literal {
	return NewLiteral(I64, "0")
}

type I32Type struct{}

var I32 = &I32Type{}

func (*I32Type) ToLLVM() string {
	return "i32"
}
func (*I32Type) ByteSize() int {
	return 4
}
func (*I32Type) Default() *Literal {
	return NewLiteral(I32, "0")
}

type I8Type struct{}

var I8 = &I8Type{}

func (*I8Type) ToLLVM() string {
	return "i8"
}
func (*I8Type) ByteSize() int {
	return 1
}
func (*I8Type) Default() *Literal {
	return NewLiteral(I8, "0")
}

type I1Type struct{}

var I1 = &I1Type{}

func (*I1Type) ToLLVM() string {
	return "i1"
}
func (*I1Type) ByteSize() int {
	return 1
}
func (*I1Type) Default() *Literal {
	return NewLiteral(I1, "0")
}

// ------------ type: pointer ------------

type Ptr struct {
	ty Type
}

func NewPtrType(ty Type) *Ptr {
	return &Ptr{ty: ty}
}
func (p *Ptr) ToLLVM() string {
	return fmt.Sprintf("%s*", p.ty.ToLLVM())
}
func (p *Ptr) ByteSize() int {
	return 8
}
func (p *Ptr) Default() *Literal {
	return NewLiteral(p, "null")
}
func (p *Ptr) Deref() Type {
	return p.ty
}

// ------------ type: struct ------------

type StructType struct {
	id     string
	fields []Type
	size   int
}

func NewStructType(id string) *StructType {
	return &StructType{id: id, fields: make([]Type, 0), size: 0}
}
func (s *StructType) SetFields(fields []Type) {
	s.size = 0
	for _, field := range fields {
		s.size += field.ByteSize()
	}
	s.fields = fields
}
func (s *StructType) ToLLVM() string {
	return fmt.Sprintf("%%struct.%s", s.id)

}
func (s *StructType) ByteSize() int {
	return s.size
}
func (s *StructType) Default() *Literal {
	return NewLiteral(s, "null")
}
func (s *StructType) GetId() string {
	return s.id
}

// ------------ type: void ------------

type VoidType struct{}

var VOID = &VoidType{}

func (*VoidType) ToLLVM() string {
	return "void"
}
func (*VoidType) ByteSize() int {
	return 0
}
func (*VoidType) Default() *Literal {
	return NewLiteral(VOID, "void")
}

// ------------ clause: typed access ------------

type Typed struct {
	ac Accessor
}

func NewTyped(ac Accessor) *Typed {
	return &Typed{ac: ac}
}
func (t *Typed) ToLLVM() string {
	return fmt.Sprintf("%s %s", t.ac.GetType().ToLLVM(), t.ac.ToLLVM())
}
