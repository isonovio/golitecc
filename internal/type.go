package internal

import (
	"fmt"
	"golite/llvm"
)

type Type interface {
	fmt.Stringer
	isType()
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
func (ty *VoidType) ToLLVMType(p *llvm.Program) llvm.Type {
	return llvm.VOID
}

// ------------ struct ptr ------------

type StructPtrType struct {
	id string
}

func NewStructPtrType(id string) *StructPtrType {
	return &StructPtrType{id}
}
func (ty *StructPtrType) GetIdent() string {
	return ty.id
}
func (ty *StructPtrType) String() string {
	return "*" + ty.id
}
func (ty *StructPtrType) isType() {}
func (ty *StructPtrType) ToLLVMType(p *llvm.Program) llvm.Type {
	return llvm.NewPtrType(p.GetStructType(ty.id))
}
