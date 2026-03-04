package arm

import "fmt"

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
)

type BinOpInstr struct {
	op  BinOp
	dst Register
	op1 Value
	op2 Value
}

func NewBinOpInstr(op BinOp, dst Register, op1 Value, op2 Value) *BinOpInstr {
	return &BinOpInstr{op: op, dst: dst, op1: op1, op2: op2}
}

func (i *BinOpInstr) ToArm() string {
	return fmt.Sprintf("%s %s, %s, %s", i.op, i.dst, i.op1.Val(), i.op2.Val())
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
