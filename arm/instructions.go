package arm

import (
	"fmt"
)

type Instruction interface {
	ToArm() string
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
	op      BinOp
	dst     Register
	op1     Register
	op2     Value
	comment string
}

func NewBinOpInstr(op BinOp, dst Register, op1 Register, op2 Value, comment string) *BinOpInstr {
	return &BinOpInstr{op: op, dst: dst, op1: op1, op2: op2, comment: comment}
}

func (i *BinOpInstr) ToArm() string {
	if i.comment == "" {
		return fmt.Sprintf("%s %s, %s, %s", i.op, i.dst, i.op1.Val(), i.op2.Val())
	}
	return fmt.Sprintf("%s %s, %s, %s\t\t//%s", i.op, i.dst, i.op1.Val(), i.op2.Val(), i.comment)
}

// ------------ mov ------------

type MovInstr struct {
	dst     Register
	src     Value
	comment string
}

func NewMovInstr(dst Register, src Value, comment string) *MovInstr {
	return &MovInstr{dst: dst, src: src, comment: comment}
}
func (i *MovInstr) ToArm() string {
	if i.comment == "" {
		return fmt.Sprintf("mov %s, %s", i.dst, i.src.Val())
	}
	return fmt.Sprintf("mov %s, %s; \t\t\t//%s", i.dst, i.src.Val(), i.comment)
}

// ------------ str ------------

type StrInstr struct {
	src     Register
	dst     Value
	comment string
}

func NewStrInstr(src Register, dst Value, comment string) *StrInstr {
	return &StrInstr{src: src, dst: dst,
		comment: comment}
}
func (i *StrInstr) ToArm() string {
	if i.comment == "" {
		return fmt.Sprintf("str %s, %s", i.src, i.dst.Val())
	}
	return fmt.Sprintf("str %s, %s \t\t\t//%s", i.src, i.dst.Val(), i.comment)
}

// ------------ ldr ------------

type LdrInstr struct {
	dst     Register
	src     Value
	comment string
}

func NewLdrInstr(dst Register, src Value, comment string) *LdrInstr {
	return &LdrInstr{dst: dst, src: src, comment: comment}
}
func (i *LdrInstr) ToArm() string {
	if i.comment == "" {
		return fmt.Sprintf("ldr %s, %s", i.dst, i.src.Val())
	}
	return fmt.Sprintf("ldr %s, %s\t\t//%s", i.dst, i.src.Val(), i.comment)
}

// ------------ ret ------------

type RetInstr struct{}

func NewRetInstr() *RetInstr {
	return &RetInstr{}
}
func (i *RetInstr) ToArm() string {
	return "ret"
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

// ------------ cmp ------------

type CsetInstr struct {
	dst     Register
	op      Cond
	comment string
}

func NewCsetInstr(dst Register, op Cond, comment string) *CsetInstr {
	return &CsetInstr{dst: dst, op: op, comment: comment}
}
func (i *CsetInstr) ToArm() string {
	return fmt.Sprintf("cset %s, %s\t\t\t//%s", i.dst.Val(), i.op, i.comment)
}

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

type CnbzInstr struct {
	op1 Register
	rg  string
}

func NewCbnzInstr(op1 Register, rg string) *CnbzInstr {
	return &CnbzInstr{op1: op1, rg: rg}
}
func (i *CnbzInstr) ToArm() string {
	return fmt.Sprintf("cbnz %s, %s", i.op1, i.rg)
}

type CbzInstr struct {
	op1 Register
	rg  string
}

func NewCbzInstr(op1 Register, rg string) *CbzInstr {
	return &CbzInstr{op1: op1, rg: rg}
}
func (i *CbzInstr) ToArm() string {
	return fmt.Sprintf("cbz %s, %s", i.op1, i.rg)
}

// ------------ b.cond ------------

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

type BCondInstr struct {
	cond Cond
	rg   string
}

func NewBCondInstr(cond Cond, rg string) *BCondInstr {
	return &BCondInstr{cond: cond, rg: rg}
}
func (i *BCondInstr) ToArm() string {
	return fmt.Sprintf("b.%s %s", i.cond, i.rg)
}
