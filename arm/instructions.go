package arm

import (
	"fmt"
)

type Instruction interface {
	ToArm() string

	// returns the register that stores the result of executing the instruction
	// if the instruction does not store a result, return X30, false
	GetResult() (Register, bool)
}

// ------------ comment ------------

type CommentInstr struct {
	comment string
}

func NewCommentInstr(comment string) *CommentInstr {
	return &CommentInstr{comment: comment}
}
func (i *CommentInstr) ToArm() string {
	return fmt.Sprintf("// %s", i.comment)
}
func (i *CommentInstr) GetResult() (Register, bool) {
	return X30, false
}

// ------------ comment ------------

type BinOp string

const (
	ADD  BinOp = "add"
	SUB  BinOp = "sub"
	MUL  BinOp = "mul"
	SDIV BinOp = "sdiv"
	AND  BinOp = "and"
	ORR  BinOp = "orr"
	EOR  BinOp = "eor"
)

type BinOpInstr struct {
	op  BinOp
	dst Register
	op1 Register
	op2 Value
}

func NewBinOpInstr(op BinOp, dst Register, op1 Register, op2 Value) *BinOpInstr {
	return &BinOpInstr{op: op, dst: dst, op1: op1, op2: op2}
}
func (i *BinOpInstr) ToArm() string {
	return fmt.Sprintf("%s %s, %s, %s", i.op, i.dst, i.op1.Val(), i.op2.Val())
}
func (i *BinOpInstr) GetResult() (Register, bool) {
	return i.dst, true
}

// ------------ mov ------------

type MovInstr struct {
	dst Register
	src Value
}

func NewMovInstr(dst Register, src Value) *MovInstr {
	return &MovInstr{dst: dst, src: src}
}
func (i *MovInstr) ToArm() string {
	return fmt.Sprintf("mov %s, %s", i.dst, i.src.Val())
}
func (i *MovInstr) GetResult() (Register, bool) {
	return i.dst, true
}

// ------------ movz ------------

type MovzInstr struct {
	dst Register
	src Value
}

func NewMovzInstr(dst Register, src Value) *MovzInstr {
	return &MovzInstr{dst: dst, src: src}
}
func (i *MovzInstr) ToArm() string {
	return fmt.Sprintf("movz %s, %s", i.dst, i.src.Val())
}
func (i *MovzInstr) GetResult() (Register, bool) {
	return i.dst, true
}

// ------------ movk ------------

type MovkInstr struct {
	dst Register
	src Value
}

func NewMovkInstr(dst Register, src Value) *MovkInstr {
	return &MovkInstr{dst: dst, src: src}
}
func (i *MovkInstr) ToArm() string {
	return fmt.Sprintf("movk %s, %s", i.dst, i.src.Val())
}
func (i *MovkInstr) GetResult() (Register, bool) {
	return i.dst, true
}

// ------------ lsl ------------

type LslInstr struct {
	dst    Register
	src    Register
	offset *Imm
}

func NewLslInstr(dst Register, src Register, offset *Imm) *LslInstr {
	return &LslInstr{dst: dst, src: src, offset: offset}
}
func (i *LslInstr) ToArm() string {
	return fmt.Sprintf("lsl %s, %s, %s", i.dst, i.src, i.offset.Val())
}
func (i *LslInstr) GetResult() (Register, bool) {
	return i.dst, true
}

// ------------ str ------------

type StrInstr struct {
	src Register
	dst Value
}

func NewStrInstr(src Register, dst Value) *StrInstr {
	return &StrInstr{src: src, dst: dst}
}
func (i *StrInstr) ToArm() string {
	return fmt.Sprintf("str %s, %s", i.src, i.dst.Val())
}
func (i *StrInstr) GetResult() (Register, bool) {
	return X30, false
}

// ------------ ldr ------------

type LdrInstr struct {
	dst Register
	src Value
}

func NewLdrInstr(dst Register, src Value) *LdrInstr {
	return &LdrInstr{dst: dst, src: src}
}
func (i *LdrInstr) ToArm() string {
	return fmt.Sprintf("ldr %s, %s", i.dst, i.src.Val())
}
func (i *LdrInstr) GetResult() (Register, bool) {
	return i.dst, true
}

// ------------ ret ------------

type RetInstr struct{}

func NewRetInstr() *RetInstr {
	return &RetInstr{}
}
func (i *RetInstr) ToArm() string {
	return "ret"
}
func (i *RetInstr) GetResult() (Register, bool) {
	return X30, false
}

// ------------ adrp ------------

type AdrpInstr struct {
	dst Register
	src Value
}

func NewAdrpInstr(dst Register, src Value) *AdrpInstr {
	return &AdrpInstr{dst: dst, src: src}
}
func (i *AdrpInstr) ToArm() string {
	return fmt.Sprintf("adrp %s, %s", i.dst, i.src.Val())
}
func (i *AdrpInstr) GetResult() (Register, bool) {
	return i.dst, true
}

// ------------ bl ------------

type BlInstr struct {
	fn string
}

func NewBlInstr(fn string) *BlInstr {
	return &BlInstr{fn: fn}
}
func (i *BlInstr) ToArm() string {
	return fmt.Sprintf("bl %s", i.fn)
}
func (i *BlInstr) GetResult() (Register, bool) {
	return X30, false
}

// ------------ bl ------------

type BInstr struct {
	rg string
}

func NewBInstr(rg string) *BInstr {
	return &BInstr{rg: rg}
}
func (i *BInstr) ToArm() string {
	return fmt.Sprintf("b %s", i.rg)
}
func (i *BInstr) GetResult() (Register, bool) {
	return X30, false
}

// ------------ cset ------------

type CsetInstr struct {
	dst Register
	op  Cond
}

func NewCsetInstr(dst Register, op Cond) *CsetInstr {
	return &CsetInstr{dst: dst, op: op}
}
func (i *CsetInstr) ToArm() string {
	return fmt.Sprintf("cset %s, %s", i.dst.Val(), i.op)
}
func (i *CsetInstr) GetDst() Register {
	return i.dst
}
func (i *CsetInstr) GetResult() (Register, bool) {
	return i.dst, true
}

// ------------ cmp ------------

type CmpInstr struct {
	op1 Register
	op2 Value
}

func NewCmpInstr(op1 Register, op2 Value) *CmpInstr {
	return &CmpInstr{op1: op1, op2: op2}
}
func (i *CmpInstr) ToArm() string {
	return fmt.Sprintf("cmp %s, %s", i.op1, i.op2.Val())
}
func (i *CmpInstr) GetResult() (Register, bool) {
	return X30, false
}

// ------------ cnbz ------------

type CnbzInstr struct {
	cond Register
	rg   string
}

func NewCbnzInstr(cond Register, rg string) *CnbzInstr {
	return &CnbzInstr{cond: cond, rg: rg}
}
func (i *CnbzInstr) ToArm() string {
	return fmt.Sprintf("cbnz %s, %s", i.cond, i.rg)
}
func (i *CnbzInstr) GetResult() (Register, bool) {
	return X30, false
}

// ------------ cond ------------

type Cond string

const (
	// EQ - equal
	EQ Cond = "eq"
	// NE - not equal
	NE Cond = "ne"
	// GE - greater or equal
	GE Cond = "ge"
	// LE - less or equal
	LE Cond = "le"
	// GT - greater
	GT Cond = "gt"
	// LT - less
	LT  Cond = "lt"
	CNE Cond = "cne"
	CE  Cond = "ce" //CE Compare Equal
)
