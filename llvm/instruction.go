package llvm

import (
	"fmt"
	"golite/arm"
	"golite/liveness"
	"strings"
)

type Instruction interface {
	Clause
	RetType() Type

	// ToSSA
	// returns the updated instruction and a boolean
	// if the boolean is false, the instruction is deleted
	// dst: the place the result of the instruction is stored
	// vars: result of dataflow analysis
	ResolveSSA(dst *Value, vars VarMap) (Instruction, bool)
	ResolveArm(livens *liveness.LvenessStack) []arm.Instruction

	// ComputeLiveness
	// returns a possible value defined by the instruction
	// returns a list of values used by the instruction
	ResolveLiveness() (*Value, []*Value)
}

// ------------ assignment ------------

type AssignInstr struct {
	// invariance: dst.type must match src.retTy
	dst *Value
	src Instruction
}

func (i *AssignInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	lst := i.src.ResolveArm(livens)
	lst = append(lst, arm.NewMoveInstruction(livens.GetRegister(i.dst.Val()).Physical(), livens.GetRegister(i.src.ToLLVM()).ToArm()))
	return lst
}

func NewAssignInstr(dst *Value, src Instruction) *AssignInstr {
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

func (i *AllocaInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	return append(make([]arm.Instruction, 0), arm.NewCommentInstruction("Ignored "+i.ty.ToLLVM()+" since it is handled in preamble"))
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
	src *Value // must be pointer
}

func (i *LoadInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	return append(make([]arm.Instruction, 0),
		arm.NewMoveInstruction(livens.GetRegister(i.src.Val()).Physical(),
			livens.GetRegister(i.src.Val()).ToArm()))
}

func NewLoadInstr(src *Value) *LoadInstr {
	return &LoadInstr{src: src}
}
func (i *LoadInstr) ToLLVM() string {
	return fmt.Sprintf("load %s, %s", i.RetType().ToLLVM(), i.src.TypedVal())
}
func (i *LoadInstr) RetType() Type {
	return i.src.Type().(*Ptr).Deref()
}

// ------------ store ------------

// ref: https://llvm.org/docs/LangRef.html#store-instruction
type StoreInstr struct {
	// invariance: dst.type is pointer to src.type
	src *Value
	dst *Value
}

// Assumes there esists in the liveness table the
func (i *StoreInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	return append(make([]arm.Instruction, 0),
		arm.NewMoveInstruction(livens.GetRegister(i.src.Val()).Physical(),
			livens.GetRegister(i.src.Val()).ToArm()))
}

func NewStoreInstr(src *Value, dst *Value) *StoreInstr {
	return &StoreInstr{src: src, dst: dst}
}
func (i *StoreInstr) ToLLVM() string {
	return fmt.Sprintf("store %s, %s", i.src.TypedVal(), i.dst.TypedVal())
}
func (i *StoreInstr) RetType() Type {
	return VOID
}

// ------------ call ------------

type CallInstr struct {
	// invariance: args match fn.args
	fn   Function
	args []*Value
}

func (i *CallInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	switch i.fn.GetBaseName() {
	case "malloc":

	case "free":

	case "printf":

	case "scanf":

	default:
		//Oh hey, not a c-func!
	}
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.fn.GetBaseName()))
}

func NewCallInstr(fn Function, args []*Value) *CallInstr {
	return &CallInstr{fn: fn, args: args}
}
func (i *CallInstr) ToLLVM() string {
	args := make([]string, len(i.args))
	for j, arg := range i.args {
		args[j] = arg.TypedVal()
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
	src *Value
	dst Type
}

func (i *BitcastInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

func NewBitcastInstr(src *Value, dst Type) *BitcastInstr {
	return &BitcastInstr{src: src, dst: dst}
}
func (i *BitcastInstr) ToLLVM() string {
	return fmt.Sprintf("bitcast %s to %s", i.src.TypedVal(), i.dst.ToLLVM())
}
func (i *BitcastInstr) RetType() Type {
	return i.dst
}

// ------------ binary operation ------------

type BinOpInstr struct {
	// invariance: op1.type == op2.type
	op  string
	op1 *Value
	op2 *Value
	ty  Type
}

func (i *BinOpInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	lst := make([]arm.Instruction, 0)
	switch i.op {
	case "add":
		return append(lst, arm.NewAddInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm(), false))
	case "sub":
		return append(lst, arm.NewSubInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm(), false))
	case "mul":
		return append(lst, arm.NewMulInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm()))
	case "div":
		return append(lst, arm.NewDivInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm()))
	case "sdiv":
		return append(lst, arm.NewDivInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm()))
	default:
		return append(lst, arm.NewBinaryInstruction(livens.GetRegister(i.op1.Val()).Physical(),
			livens.GetRegister(i.op1.Val()).ToArm(),
			livens.GetRegister(i.op2.Val()).ToArm(),
			i.op))
	}
}

func NewBinOpInstr(op string, op1 *Value, op2 *Value) *BinOpInstr {
	return &BinOpInstr{op: op, op1: op1, op2: op2, ty: op1.ty}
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
	op1 *Value
	op2 *Value
	ty  Type
}

func (i *IcmpInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	lst := make([]arm.Instruction, 0)
	lst = append(lst,
		arm.NewCommentInstruction("impliment "+i.ToLLVM()))
	//arm.NewCompareInstruction(arm.X0, i.op1.Val(), i.op2.val, true))
	return lst
}

func NewIcmpInstr(op string, op1 *Value, op2 *Value) *IcmpInstr {
	return &IcmpInstr{op: op, op1: op1, op2: op2, ty: op1.ty}
}
func (i *IcmpInstr) ToLLVM() string {
	return fmt.Sprintf("icmp %s %s %s, %s", i.op, i.ty.ToLLVM(), i.op1.Val(), i.op2.Val())
}
func (i *IcmpInstr) RetType() Type {
	return I1
}

// ------------ ret ------------

type RetInstr struct {
	val *Value
}

func (i *RetInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

func NewRetInstr(val *Value) *RetInstr {
	return &RetInstr{val: val}
}
func (i *RetInstr) ToLLVM() string {
	if i.val.Type() == VOID {
		return "ret void"
	} else {
		return fmt.Sprintf("ret %s", i.val.TypedVal())
	}

}
func (i *RetInstr) RetType() Type {
	return VOID
}

// ------------ br1 ------------

type Br1Instr struct {
	lb *Block
}

func (i *Br1Instr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	return append(make([]arm.Instruction, 0),
		arm.NewBranchDirectLabelInstructionDetailed(i.lb.ToLabel(), i.ToLLVM()))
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

// ------------ br2 ------------

type Br2Instr struct {
	cond *Value
	lb1  *Block
	lb2  *Block
}

func (i *Br2Instr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewConditionalBranchDirectLabelInstruction(i.lb1.ToLabel(), arm.ConvertToBranchCondition(i.cond.Val())),
		arm.NewBranchDirectLabelInstruction(i.lb2.ToLabel()))
}

func NewBr2Instr(cond *Value, lb1 *Block, lb2 *Block) *Br2Instr {
	return &Br2Instr{cond: cond, lb1: lb1, lb2: lb2}
}
func (i *Br2Instr) ToLLVM() string {
	return fmt.Sprintf("br %s, label %s, label %s", i.cond.TypedVal(), i.lb1.ToLLVM(), i.lb2.ToLLVM())
}
func (i *Br2Instr) RetType() Type {
	return VOID
}

// ------------ getelementptr ------------

type GetElementPtrInstr struct {
	src    *Value // src.type must be pointer
	offset int
	ty     Type
}

func (i *GetElementPtrInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
}

func NewGetElementPtrInstr(src *Value, offset int) *GetElementPtrInstr {
	innerTy := src.Type().(*Ptr).Deref()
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
		i.src.Type().(*Ptr).Deref().ToLLVM(),
		i.src.TypedVal(),
		I32_ZERO.TypedVal(),
		I32.Const(i.offset).TypedVal(),
	)
}
func (i *GetElementPtrInstr) RetType() Type {
	return i.ty
}

// ------------ phi ------------

type PhiInstr struct {
	phi Phi // length must be > 0
}

func (i *PhiInstr) ResolveArm(livens *liveness.LvenessStack) []arm.Instruction {
	//TODO implement me
	return append(make([]arm.Instruction, 0),
		arm.NewCommentInstruction("Implement me "+i.ToLLVM()))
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

type Phi map[*Block]*Value

// if all values are the same, return theSameValue, true
// otherwise, return false
// assumes that phi is not empty
func phiAllSame(phi Phi) (*Value, bool) {
	var first *Value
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
		return v.ty
	}
	panic("phi is empty")
}
