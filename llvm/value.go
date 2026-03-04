package llvm

import (
	"fmt"
	"golite/arm"
	"strings"
)

type Value interface {
	Ty() Type
	Val() string

	// return arm value that can access the llvm ir value
	// can use rg to add intermediate instructions
	ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value
}

func TypedVal(v Value) string {
	return fmt.Sprintf("%s %s", v.Ty().ToLLVM(), v.Val())
}
func ValueEqual(a, b Value) bool {
	return a.Val() == b.Val()
}

// ------------ register ------------

type Register struct {
	id string
	ty Type
}

func NewRegister(id string, ty Type) *Register {
	return &Register{id: id, ty: ty}
}
func (v *Register) Ty() Type {
	return v.ty
}
func (v *Register) Val() string {
	return fmt.Sprintf("%%_%s", v.id)
}
func (v *Register) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	oosReg := fn.registers[v.id]
	if oosReg.spillOffset == -1 {
		return oosReg.physical
	} else {
		rg.AddInstr(arm.NewLdrInstr(dst, arm.NewMemLocale(arm.SP, 2+oosReg.spillOffset)))
		return dst
	}
}

// ------------ global var ------------

type GlobalVar struct {
	id string
	ty Type
}

func NewGlobalVar(id string, ty Type) *GlobalVar {
	return &GlobalVar{id: id, ty: ty}
}
func (v *GlobalVar) Ty() Type {
	return v.ty
}
func (v *GlobalVar) Val() string {
	return fmt.Sprintf("@%s", v.id)
}

func (v *GlobalVar) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	armVar := p.GetGlobalVar(v.id)
	rg.AddInstr(arm.NewAdrpInstr(dst, armVar))
	rg.AddInstr(arm.NewBinOpInstr(arm.ADD, dst, dst, arm.NewLo12(armVar)))
	return arm.NewMemLocale(dst, 0)
}

// ------------ local var ------------

type LocalVar struct {
	id string
	ty Type
}

func NewLocalVar(id string, ty Type) *LocalVar {
	return &LocalVar{id: id, ty: ty}
}
func (v *LocalVar) Ty() Type {
	return v.ty
}
func (v *LocalVar) Val() string {
	return fmt.Sprintf("%%%s", v.id)
}
func (v *LocalVar) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	panic("local variables should not exist in arm")
}

// ------------ i64 literal ------------

type I64Lit struct {
	val int
}

func NewI64Lit(val int) *I64Lit {
	return &I64Lit{val: val}
}
func (v *I64Lit) Ty() Type {
	return I64
}
func (v *I64Lit) Val() string {
	return fmt.Sprintf("%d", v.val)
}
func (v *I64Lit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	return arm.NewIntLit(v.val)
}

// ------------ i32 literal ------------

type I32Lit struct {
	val int
}

func NewI32Lit(val int) *I32Lit {
	return &I32Lit{val: val}
}
func (v *I32Lit) Ty() Type {
	return I32
}
func (v *I32Lit) Val() string {
	return fmt.Sprintf("%d", v.val)
}
func (v *I32Lit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	return arm.NewIntLit(v.val)
}

// ------------ i8 literal ------------

type I8Lit struct {
	val int
}

func NewI8Lit(val int) *I8Lit {
	return &I8Lit{val: val}
}
func (v *I8Lit) Ty() Type {
	return I8
}
func (v *I8Lit) Val() string {
	return fmt.Sprintf("%d", v.val)
}
func (v *I8Lit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	return arm.NewIntLit(v.val)
}

// ------------ i1 literal ------------

type I1Lit struct {
	val int
}

func NewI1Lit(val int) *I1Lit {
	return &I1Lit{val: val}
}
func (v *I1Lit) Ty() Type {
	return I1
}
func (v *I1Lit) Val() string {
	return fmt.Sprintf("%d", v.val)
}
func (v *I1Lit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	return arm.NewIntLit(v.val)
}

// ------------ void value ------------

type VoidVal struct{}

func NewVoidVal() *VoidVal {
	return &VoidVal{}
}
func (v *VoidVal) Ty() Type {
	return VOID
}
func (v *VoidVal) Val() string {
	return ""
}
func (v *VoidVal) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	panic("cannot resolve void value")
}

// ------------ ptr literal ------------

type PtrLit struct {
	ty  Type
	val string
}

func NewPtrLit(ty Type, val string) *PtrLit {
	return &PtrLit{ty: ty, val: val}
}
func (v *PtrLit) Ty() Type {
	return v.ty
}
func (v *PtrLit) Val() string {
	return v.val
}
func (v *PtrLit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	if v.val != "null" {
		panic("cannot translate none null iterals")
	}
	return arm.NewIntLit(0)
}

// ------------ string literal ------------

type StrLit struct {
	val string
	ty  Type
}

func NewStrLit(str string) *StrLit {
	cstr, cstrLen := ToCString(str)
	rawTy := NewArrayType(I8, cstrLen)
	return &StrLit{val: cstr, ty: rawTy}
}
func (v *StrLit) Ty() Type {
	return v.ty
}
func (v *StrLit) Val() string {
	return v.val
}
func (v *StrLit) ResolveArm(dst arm.Register, fn *OOSFunc, p *arm.Program, rg *arm.Region) arm.Value {
	panic("cannot translate string literal")
}

// ------------ static string ------------

type StaticStr struct {
	ptr  *GlobalVar
	raw  *StrLit
	orig string
}

func NewStaticStr(id int, str string) *StaticStr {
	raw := NewStrLit(str)

	ptrTy := NewPtrType(raw.Ty())
	ptrId := fmt.Sprintf("_str_%d", id)
	ptr := NewGlobalVar(ptrId, ptrTy)

	return &StaticStr{ptr: ptr, raw: raw, orig: str}
}
func (s *StaticStr) Declare() string {
	return fmt.Sprintf("%s = private unnamed_addr constant %s", s.ptr.Val(), TypedVal(s.raw))
}

// convert string to LLVM c string
// return c string and its length
// 1. replace '%d' with '%ld'
// 2. escape characters, e.g., \n -> \0A
// 3. append '\00'
func ToCString(s string) (string, int) {
	s = strings.ReplaceAll(s, "\\n", "\n")
	s = strings.ReplaceAll(s, "%d", "%ld")
	cstrLen := len(s) + 1

	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c > 0x7e || c == '"' || c == '\\' {
			fmt.Fprintf(&b, `\%02X`, c)
		} else {
			b.WriteByte(c)
		}
	}

	b.WriteString(`\00`)

	cstr := `c"` + b.String() + `"`
	return cstr, cstrLen
}
