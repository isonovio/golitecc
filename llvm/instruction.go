package llvm

import (
	"fmt"
	"golite/arm"
	"strings"
)

type Instruction interface {
	Clause
	RetType() Type

	// ResolveConst
	// fold constants
	// if instruction is not folded, return it
	// if resolves to a const value, return it
	ResolveConst(lookup map[*Register]Value) (Instruction, Value)

	// ResolveSSA
	// returns the updated instruction and a boolean
	// if the boolean is false, the instruction is deleted
	// dst: the place the result of the instruction is stored
	// vars: result of dataflow analysis
	ResolveSSA(dst Value, vars VarMap) (Instruction, bool)

	// ResolveLiveness
	// returns a possible value defined by the instruction
	// returns a list of values used by the instruction
	ResolveLiveness() (Value, []Value)

	// ToARM
	ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region)
}

// ------------ assignment ------------

type AssignInstr struct {
	// invariance: dst.type must match src.retTy
	dst Value
	src Instruction
}

func NewAssignInstr(dst Value, src Instruction) *AssignInstr {
	return &AssignInstr{dst: dst, src: src}
}
func (i *AssignInstr) ToLLVM() string {
	if i.src.RetType() == VOID {
		return i.src.ToLLVM()
	} else {
		return fmt.Sprintf("%s = %s", i.dst.Val(), i.src.ToLLVM())
	}
}
func (i *AssignInstr) RetType() Type {
	return VOID
}

// ------------ alloca ------------

type AllocaInstr struct {
	ty Type
}

func NewAllocaInstr(ty Type) *AllocaInstr {
	return &AllocaInstr{ty: ty}
}
func (i *AllocaInstr) ToLLVM() string {
	return fmt.Sprintf("alloca %s", i.ty.ToLLVM())
}
func (i *AllocaInstr) RetType() Type {
	return NewPtrType(i.ty)
}

// ------------ load ------------

type LoadInstr struct {
	src Value // must be pointer
}

func NewLoadInstr(src Value) *LoadInstr {
	return &LoadInstr{src: src}
}
func (i *LoadInstr) ToLLVM() string {
	return fmt.Sprintf("load %s, %s", i.RetType().ToLLVM(), TypedVal(i.src))
}
func (i *LoadInstr) RetType() Type {
	return i.src.Ty().(*Ptr).Deref()
}

// ------------ store ------------

// ref: https://llvm.org/docs/LangRef.html#store-instruction
type StoreInstr struct {
	// invariance: dst.type is pointer to src.type
	src Value
	dst Value
}

func NewStoreInstr(src Value, dst Value) *StoreInstr {
	return &StoreInstr{src: src, dst: dst}
}
func (i *StoreInstr) ToLLVM() string {
	return fmt.Sprintf("store %s, %s", TypedVal(i.src), TypedVal(i.dst))
}
func (i *StoreInstr) RetType() Type {
	return VOID
}

// ------------ call ------------

type CallInstr struct {
	// invariance: args match fn.args
	fn   Function
	args []Value
}

func NewCallInstr(fn Function, args []Value) *CallInstr {
	return &CallInstr{fn: fn, args: args}
}
func (i *CallInstr) ToLLVM() string {
	args := make([]string, len(i.args))
	for j, arg := range i.args {
		args[j] = TypedVal(arg)
	}

	return fmt.Sprintf(
		"call %s (%s) %s(%s)",
		i.fn.GetReturnType().ToLLVM(),
		i.fn.FormatArgs(),
		i.fn.ToLLVM(),
		strings.Join(args, ", "),
	)
}
func (i *CallInstr) RetType() Type {
	return i.fn.GetReturnType()
}

// ------------ bitcast ------------

type BitcastInstr struct {
	src Value
	dst Type
}

func NewBitcastInstr(src Value, dst Type) *BitcastInstr {
	return &BitcastInstr{src: src, dst: dst}
}
func (i *BitcastInstr) ToLLVM() string {
	return fmt.Sprintf("bitcast %s to %s", TypedVal(i.src), i.dst.ToLLVM())
}
func (i *BitcastInstr) RetType() Type {
	return i.dst
}

// ------------ binary operation ------------

type BinOpInstr struct {
	// invariance: op1.type == op2.type
	op  string
	op1 Value
	op2 Value
	ty  Type
}

func NewBinOpInstr(op string, op1 Value, op2 Value) *BinOpInstr {
	return &BinOpInstr{op: op, op1: op1, op2: op2, ty: op1.Ty()}
}
func (i *BinOpInstr) ToLLVM() string {
	return fmt.Sprintf(
		"%s %s %s, %s",
		i.op,
		i.ty.ToLLVM(),
		i.op1.Val(),
		i.op2.Val(),
	)
}
func (i *BinOpInstr) RetType() Type {
	return i.ty
}

// ------------ icmp ------------

type IcmpInstr struct {
	// invariance: op1.type == op2.type
	op  string
	op1 Value
	op2 Value
	ty  Type
}

func NewIcmpInstr(op string, op1 Value, op2 Value) *IcmpInstr {
	return &IcmpInstr{op: op, op1: op1, op2: op2, ty: op1.Ty()}
}
func (i *IcmpInstr) ToLLVM() string {
	return fmt.Sprintf("icmp %s %s %s, %s", i.op, i.ty.ToLLVM(), i.op1.Val(), i.op2.Val())
}
func (i *IcmpInstr) RetType() Type {
	return I1
}

// ------------ ret ------------

type RetInstr struct {
	val Value
}

func NewRetInstr(val Value) *RetInstr {
	return &RetInstr{val: val}
}
func (i *RetInstr) ToLLVM() string {
	if i.val.Ty() == VOID {
		return "ret void"
	} else {
		return fmt.Sprintf("ret %s", TypedVal(i.val))
	}

}
func (i *RetInstr) RetType() Type {
	return VOID
}

// ------------ br1 ------------

type Br1Instr struct {
	lb *Block
}

func NewBr1Instr(lb *Block) *Br1Instr {
	return &Br1Instr{lb: lb}
}
func (i *Br1Instr) ToLLVM() string {
	return fmt.Sprintf("br label %s", i.lb.ToLLVM())
}
func (i *Br1Instr) RetType() Type {
	return VOID
}
func (i *Br1Instr) ArmBranchLabel() string {
	return "." + i.lb.ToLabel() + "_"
}

// ------------ br2 ------------

type Br2Instr struct {
	cond Value
	lb1  *Block
	lb2  *Block
}

func NewBr2Instr(cond Value, lb1 *Block, lb2 *Block) *Br2Instr {
	return &Br2Instr{cond: cond, lb1: lb1, lb2: lb2}
}
func (i *Br2Instr) ToLLVM() string {
	return fmt.Sprintf("br %s, label %s, label %s", TypedVal(i.cond), i.lb1.ToLLVM(), i.lb2.ToLLVM())
}
func (i *Br2Instr) RetType() Type {
	return VOID
}
func (i *Br2Instr) ArmBranchLabelLb1() string {
	return "." + i.lb1.ToLabel() + "_"
}
func (i *Br2Instr) ArmBranchLabelLb2() string {
	return "." + i.lb2.ToLabel() + "_"
}

// ------------ getelementptr ------------

type GetElementPtrInstr struct {
	src    Value // src.type must be pointer
	offset int
	ty     Type
}

func NewGetElementPtrInstr(src Value, offset int) *GetElementPtrInstr {
	innerTy := src.Ty().(*Ptr).Deref()
	var ty Type
	switch innerTy := innerTy.(type) {
	case *StructType:
		ty = innerTy.fields[offset]
	case *ArrayType:
		ty = innerTy.ty
	default:
		panic("not a compound type")
	}

	return &GetElementPtrInstr{
		src:    src, // must be struct pointer
		offset: offset,
		ty:     ty,
	}
}
func (i *GetElementPtrInstr) ToLLVM() string {
	return fmt.Sprintf(
		"getelementptr %s, %s, %s, %s",
		i.src.Ty().(*Ptr).Deref().ToLLVM(),
		TypedVal(i.src),
		TypedVal(I32_ZERO),
		TypedVal(I32.Const(i.offset)),
	)
}
func (i *GetElementPtrInstr) RetType() Type {
	return i.ty
}

// ------------ phi ------------

type PhiInstr struct {
	phi Phi // length must be > 0
}

func NewPhiInstr(phi Phi) *PhiInstr {
	if len(phi) == 0 {
		panic("phi must have at least one value")
	}
	return &PhiInstr{phi: phi}
}
func (i *PhiInstr) ToLLVM() string {
	labels := []string{}
	for b, v := range i.phi {
		str := fmt.Sprintf("[%s, %s]", v.Val(), b.ToLLVM())
		labels = append(labels, str)
	}
	labelsStr := strings.Join(labels, ", ")

	return fmt.Sprintf("phi %s %s", i.RetType().ToLLVM(), labelsStr)
}
func (i *PhiInstr) RetType() Type {
	return phiType(i.phi)
}

type Phi map[*Block]Value

// if all values are the same, return theSameValue, true
// otherwise, return false
// assumes that phi is not empty
func phiAllSame(phi Phi) (Value, bool) {
	var first Value
	hasFirst := false

	for _, v := range phi {
		if !hasFirst {
			first = v
			hasFirst = true
			continue
		}
		if v != first {
			return nil, false
		}
	}
	if hasFirst {
		return first, true
	}
	panic("phi is empty")
}

// returns the type of values in a phi
// assumes that phi is not empty
func phiType(phi Phi) Type {
	for _, v := range phi {
		return v.Ty()
	}
	panic("phi is empty")
}

// ------------ mov ------------
// pseudo instruction

type MovInstr struct {
	dst Value
	src Value
}

func NewMovInstr(dst Value, src Value) *MovInstr {
	return &MovInstr{dst: dst, src: src}
}
func (i *MovInstr) ToLLVM() string {
	return fmt.Sprintf("[PSEUDO] %s = %s", i.dst.Val(), TypedVal(i.src))
}
func (i *MovInstr) RetType() Type {
	panic("mov is a pseudo instruction")
}
