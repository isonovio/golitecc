package llvm

import (
	"fmt"
	"strings"
)

type Instruction interface {
	Clause
	isInstruction()
}

// ------------ alloca ------------

type AllocaInstr struct {
	dst Accessor // must be pointer type
}

func NewAllocaInstr(dst Accessor, ty Type) *AllocaInstr {
	return &AllocaInstr{
		dst: dst,
	}
}
func (i AllocaInstr) ToLLVM() string {
	ty := i.dst.GetType().(*Ptr)
	return fmt.Sprintf("%s = alloca %s", i.dst.ToLLVM(), ty.Deref().ToLLVM())
}
func (i AllocaInstr) isInstruction() {}

// ------------ store ------------

// ref: https://llvm.org/docs/LangRef.html#store-instruction
type StoreInstr struct {
	src Accessor
	dst Accessor // must be pointer type
}

func NewStoreInstr(src Accessor, dst Accessor) *StoreInstr {
	return &StoreInstr{
		src: src,
		dst: dst,
	}
}
func (i *StoreInstr) ToLLVM() string {
	return fmt.Sprintf("store %s, %s", NewTyped(i.src).ToLLVM(), NewTyped(i.dst).ToLLVM())
}
func (i *StoreInstr) isInstruction() {}

// ------------ call ------------

type CallInstr struct {
	dst  *Register
	fn   Function
	args []Accessor
}

func NewCallInstr(dst *Register, fn Function, args []Accessor) *CallInstr {
	return &CallInstr{
		dst:  dst,
		fn:   fn,
		args: args,
	}
}
func (i *CallInstr) ToLLVM() string {
	args := make([]string, len(i.args))
	for j, arg := range i.args {
		args[j] = NewTyped(arg).ToLLVM()
	}
	argsStr := strings.Join(args, ", ")

	callStr := fmt.Sprintf("call %s (%s) %s(%s)", i.fn.GetReturnType().ToLLVM(), i.fn.FormatParams(), i.fn.ToLLVM(), argsStr)
	if i.fn.GetReturnType() == VOID {
		return callStr
	} else {
		return fmt.Sprintf("%s = %s", i.dst.ToLLVM(), callStr)
	}
}
func (i *CallInstr) isInstruction() {}

// ------------ load array ------------

type LoadStaticStr struct {
	dst *Register
	str *StaticStr
}

func NewLoadStaticStr(dst *Register, str *StaticStr) *LoadStaticStr {
	return &LoadStaticStr{
		dst: dst,
		str: str,
	}
}
func (i *LoadStaticStr) ToLLVM() string {
	len := i.str.len
	return fmt.Sprintf("%s = getelementptr [%d x i8], [%d x i8]* %s, i32 0, i32 0", i.dst.ToLLVM(), len, len, i.str.ToLLVM())
}
func (i *LoadStaticStr) isInstruction() {}

// ------------ br1 ------------

type Br1Instr struct {
	Next *Block
}

func NewBr1Instr(next *Block) *Br1Instr {
	return &Br1Instr{
		Next: next,
	}
}
func (i *Br1Instr) ToLLVM() string {
	return fmt.Sprintf("br label %s", i.Next.ToLLVM())
}
func (i *Br1Instr) isInstruction() {}

// ------------ br2 ------------

type Br2Instr struct {
	cond Accessor
	Then *Block
	Else *Block
}

func NewBr2Instr(cond Accessor, Then *Block, Else *Block) *Br2Instr {
	return &Br2Instr{
		cond: cond,
		Then: Then,
		Else: Else,
	}
}
func (i *Br2Instr) ToLLVM() string {
	return fmt.Sprintf("br i1 %s, label %s, label %s", i.cond.ToLLVM(), i.Then.ToLLVM(), i.Else.ToLLVM())
}
func (i *Br2Instr) isInstruction() {}

// ------------ ret val ------------

type RetValInstr struct {
	val Accessor
}

func NewRetValInstr(val Accessor) *RetValInstr {
	return &RetValInstr{
		val: val,
	}
}
func (i RetValInstr) ToLLVM() string {
	return fmt.Sprintf("ret %s", NewTyped(i.val).ToLLVM())
}
func (i *RetValInstr) isInstruction() {}

// ------------ ret void ------------

type RetVoidInstr struct{}

func NewRetVoidInstr() *RetVoidInstr {
	return &RetVoidInstr{}
}
func (i RetVoidInstr) ToLLVM() string {
	return "ret void"
}
func (i *RetVoidInstr) isInstruction() {}

// ------------ field access ------------

type FieldAccessInstr struct {
	dst    *Register
	src    Accessor
	offset int
}

func NewFieldAccessInstr(dst *Register, src Accessor, offset int) *FieldAccessInstr {
	return &FieldAccessInstr{
		dst:    dst,
		src:    src, // must be struct pointer
		offset: offset,
	}
}
func (i FieldAccessInstr) ToLLVM() string {
	ty := i.src.GetType().(*Ptr).Deref().(*StructType)
	return fmt.Sprintf("%s = getelementptr %s, %s, i32 0, i32 %d", i.dst.ToLLVM(), ty.ToLLVM(), NewTyped(i.src).ToLLVM(), i.offset)
}
func (i FieldAccessInstr) isInstruction() {}

// ------------ load ------------

type LoadInstr struct {
	dst *Register
	src Accessor // must be pointer
}

func NewLoadInstr(dst *Register, src Accessor) *LoadInstr {
	return &LoadInstr{
		dst: dst,
		src: src,
	}
}
func (i LoadInstr) ToLLVM() string {
	return fmt.Sprintf("%s = load %s, %s", i.dst.ToLLVM(), i.dst.GetType().ToLLVM(), NewTyped(i.src).ToLLVM())
}
func (i LoadInstr) isInstruction() {}

// ------------ bitcast ------------

type BitcastInstr struct {
	dst *Register
	src Accessor
}

func NewBitcastInstr(dst *Register, src Accessor) *BitcastInstr {
	return &BitcastInstr{
		dst: dst,
		src: src,
	}
}
func (i BitcastInstr) ToLLVM() string {
	return fmt.Sprintf("%s = bitcast %s to %s", i.dst.ToLLVM(), NewTyped(i.src).ToLLVM(), i.dst.GetType().ToLLVM())
}
func (i BitcastInstr) isInstruction() {}

// ------------ icmp ------------

type IcmpInstr struct {
	dst  *Register
	op   string
	src1 Accessor
	src2 Accessor
}

func NewIcmpInstr(dst *Register, op string, src1 Accessor, src2 Accessor) *IcmpInstr {
	return &IcmpInstr{
		dst:  dst,
		op:   op,
		src1: src1,
		src2: src2,
	}
}
func (i IcmpInstr) ToLLVM() string {
	return fmt.Sprintf("%s = icmp %s %s %s, %s", i.dst.ToLLVM(), i.op, i.src1.GetType().ToLLVM(), i.src1.ToLLVM(), i.src2.ToLLVM())
}
func (i IcmpInstr) isInstruction() {}

// ------------ binary operation ------------

type BinOpInstr struct {
	dst  *Register
	op   string
	src1 Accessor
	src2 Accessor
}

func NewBinOpInstr(dst *Register, op string, src1 Accessor, src2 Accessor) *BinOpInstr {
	return &BinOpInstr{
		dst:  dst,
		op:   op,
		src1: src1,
		src2: src2,
	}
}
func (i BinOpInstr) ToLLVM() string {
	return fmt.Sprintf("%s = %s %s %s, %s", i.dst.ToLLVM(), i.op, i.dst.GetType().ToLLVM(), i.src1.ToLLVM(), i.src2.ToLLVM())
}
func (i BinOpInstr) isInstruction() {}
