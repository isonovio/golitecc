package llvm

import "fmt"

// ------------ type ------------

type Type interface {
	Clause
	ByteSize() int
	Default() *Value
}

// ------------ type: integral ------------

// ------------ type: integral: i64 ------------

type I64Type struct{}

var I64 = &I64Type{}
var I64_ZERO = I64.Const(0)

func (*I64Type) ToLLVM() string {
	return "i64"
}
func (*I64Type) ByteSize() int {
	return 8
}
func (ty *I64Type) Const(v int) *Value {
	return NewValue(I64, fmt.Sprintf("%d", v))
}
func (*I64Type) Default() *Value {
	return I64_ZERO
}

// ------------ type: integral: i32 ------------

type I32Type struct{}

var I32 = &I32Type{}
var I32_ZERO = I32.Const(0)

func (*I32Type) ToLLVM() string {
	return "i32"
}
func (*I32Type) ByteSize() int {
	return 4
}
func (ty *I32Type) Const(v int) *Value {
	return NewValue(I32, fmt.Sprintf("%d", v))
}
func (*I32Type) Default() *Value {
	return I32_ZERO
}

// ------------ type: integral: i8 ------------

type I8Type struct{}

var I8 = &I8Type{}
var I8_ZERO = I8.Const(0)

func (*I8Type) ToLLVM() string {
	return "i8"
}
func (*I8Type) ByteSize() int {
	return 1
}
func (ty *I8Type) Const(v int) *Value {
	return NewValue(I8, fmt.Sprintf("%d", v))
}
func (*I8Type) Default() *Value {
	return I8_ZERO
}

// ------------ type: integral: i1 ------------

type I1Type struct{}

var I1 = &I1Type{}
var TRUE = I1.Const(1)
var FALSE = I1.Const(0)

func (*I1Type) ToLLVM() string {
	return "i1"
}
func (*I1Type) ByteSize() int {
	return 1
}
func (ty *I1Type) Const(v int) *Value {
	return NewValue(I1, fmt.Sprintf("%d", v))
}
func (*I1Type) Default() *Value {
	return FALSE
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
func (p *Ptr) Null() *Value {
	return NewValue(p, "null")
}
func (p *Ptr) Default() *Value {
	return p.Null()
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
	maxSize := 0
	for _, field := range fields {
		if field.ByteSize() > maxSize {
			maxSize = field.ByteSize()
		}
	}
	s.size = maxSize * len(fields)
	s.fields = fields
}
func (s *StructType) ToLLVM() string {
	return fmt.Sprintf("%%struct.%s", s.id)

}
func (s *StructType) ByteSize() int {
	return s.size
}
func (s *StructType) Default() *Value {
	return NewValue(s, "")
}
func (s *StructType) GetId() string {
	return s.id
}

// ------------ type: array ------------

type ArrayType struct {
	ty   Type
	len  int
	size int
}

func NewArrayType(ty Type, len int) *ArrayType {
	return &ArrayType{
		ty:   ty,
		len:  len,
		size: ty.ByteSize() * len,
	}
}
func (ty *ArrayType) ToLLVM() string {
	return fmt.Sprintf("[%d x %s]", ty.len, ty.ty.ToLLVM())
}
func (ty *ArrayType) ByteSize() int {
	return ty.size
}
func (ty *ArrayType) Default() *Value {
	return NewValue(ty, "")
}

// ------------ type: void ------------

type VoidType struct{}

var VOID = &VoidType{}
var VOID_VAL = VOID.Default()

func (*VoidType) ToLLVM() string {
	return "void"
}
func (*VoidType) ByteSize() int {
	return 0
}
func (*VoidType) Default() *Value {
	return NewValue(VOID, "")
}
