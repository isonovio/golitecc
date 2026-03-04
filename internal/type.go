package internal

import (
	"fmt"
	"golite/llvm"
)

type Type interface {
	fmt.Stringer
	isType()
	ToLLVMType(p *llvm.Module) llvm.Type
}

// ------------ bool ------------

const _BOOL_TYPE_STR string = "bool"

type BoolType struct{}

func (b *BoolType) ToArm() string {
	//TODO implement me
	panic("implement me")
}

var BOOL = &BoolType{}

func (boolType *BoolType) String() string {
	return _BOOL_TYPE_STR
}
func (ty *BoolType) isType() {}
func (ty *BoolType) ToLLVMType(p *llvm.Module) llvm.Type {
	return llvm.I1
}

// ------------ int ------------

const _INT_TYPE_STR string = "int"

type IntType struct{}

func (i *IntType) ToArm() string {
	//TODO implement me
	panic("implement me")
}

var INT = &IntType{}

func (intType *IntType) String() string {
	return _INT_TYPE_STR
}
func (ty *IntType) isType() {}
func (ty *IntType) ToLLVMType(p *llvm.Module) llvm.Type {
	return llvm.I64
}

// ------------ void ------------

const _VOID_TYPE_STR string = "void"

type VoidType struct{}

func (v *VoidType) ToArm() string {
	//TODO implement me
	panic("implement me")
}

var VOID = &VoidType{}

func (voidType *VoidType) String() string {
	return _VOID_TYPE_STR
}
func (ty *VoidType) isType() {}
func (ty *VoidType) ToLLVMType(p *llvm.Module) llvm.Type {
	return llvm.VOID
}

// ------------ struct ptr ------------

type StructPtrType struct {
	id string
}

func (ty *StructPtrType) ToArm() string {
	//TODO implement me
	panic("implement me")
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
func (ty *StructPtrType) ToLLVMType(p *llvm.Module) llvm.Type {
	return llvm.NewPtrType(p.GetStructType(ty.id))
}
