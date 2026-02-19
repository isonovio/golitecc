package internal

import (
	"fmt"
	"golite/llvm"
)

type Type interface {
	fmt.Stringer
	isType()
	SatisfiedBy(rval Type) bool
	ToLLVMType(p *llvm.Program) llvm.Type
}

// ------------ bool ------------

const _BOOL_TYPE_STR string = "bool"

type BoolType struct{}

var BOOL = &BoolType{}

func (boolType *BoolType) String() string {
	return _BOOL_TYPE_STR
}
func (ty *BoolType) isType() {}
func (ty *BoolType) SatisfiedBy(rval Type) bool {
	return ty == rval
}
func (ty *BoolType) ToLLVMType(p *llvm.Program) llvm.Type {
	return llvm.I1
}

// ------------ int ------------

const _INT_TYPE_STR string = "int"

type IntType struct{}

var INT = &IntType{}

func (intType *IntType) String() string {
	return _INT_TYPE_STR
}
func (ty *IntType) isType() {}
func (ty *IntType) SatisfiedBy(rval Type) bool {
	return ty == rval
}
func (ty *IntType) ToLLVMType(p *llvm.Program) llvm.Type {
	return llvm.I64
}

// ------------ void ------------

const _VOID_TYPE_STR string = "void"

type VoidType struct{}

var VOID = &VoidType{}

func (voidType *VoidType) String() string {
	return _VOID_TYPE_STR
}
func (ty *VoidType) isType() {}
func (ty *VoidType) SatisfiedBy(rval Type) bool {
	return false
}
func (ty *VoidType) ToLLVMType(p *llvm.Program) llvm.Type {
	return llvm.VOID
}

// ------------ nil ptr ------------

const _NIL_PTR_STR string = "nil"

type NilPtrType struct{}

var NIL = &NilPtrType{}

func (ty *NilPtrType) String() string {
	return _NIL_PTR_STR
}
func (ty *NilPtrType) isType() {}
func (ty *NilPtrType) SatisfiedBy(rval Type) bool {
	return false
}
func (ty *NilPtrType) ToLLVMType(p *llvm.Program) llvm.Type {
	return llvm.NewPtrType(llvm.I8)
}

// ------------ struct ptr ------------

type StructPtrType struct {
	Id string
}

var StructDecls = make(map[string]*StructPtrType)

func GetStructPtrType(id string) *StructPtrType {
	if ty, ok := StructDecls[id]; ok {
		return ty
	}
	ty := NewStructType(id)
	StructDecls[id] = ty
	return ty
}

func NewStructType(id string) *StructPtrType {
	return &StructPtrType{id}
}
func (structType *StructPtrType) String() string {
	return "*" + structType.Id
}
func (ty *StructPtrType) isType() {}
func (ty *StructPtrType) SatisfiedBy(rval Type) bool {
	return ty == rval || rval == NIL
}
func (ty *StructPtrType) ToLLVMType(p *llvm.Program) llvm.Type {
	return llvm.NewPtrType(p.GetStructType(ty.Id))
}
