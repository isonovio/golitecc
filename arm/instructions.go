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
	ADD BinOp = "add"
	SUB BinOp = "sub"
)

type BinOpInstr struct {
	op  BinOp
	dst Register
	op1 string
	op2 string
}

func NewBinOpInstr(op BinOp, dst Register, op1 string, op2 string) *BinOpInstr {
	return &BinOpInstr{op: op, dst: dst, op1: op1, op2: op2}
}

func (i *BinOpInstr) ToArm() string {
	return fmt.Sprintf("%s %s, %s, %s", i.op, i.dst, i.op1, i.op2)
}

// ------------ mov ------------

type MovInstr struct {
	dst Register
	src string
}

func NewMovInstr(dst Register, src string) *MovInstr {
	return &MovInstr{dst: dst, src: src}
}
func (i *MovInstr) ToArm() string {
	return fmt.Sprintf("mov %s, %s", i.dst, i.src)
}

// ------------ str ------------

type StrInstr struct {
	src Register
	dst string
}

func NewStrInstr(src Register, dst string) *StrInstr {
	return &StrInstr{src: src, dst: dst}
}
func (i *StrInstr) ToArm() string {
	return fmt.Sprintf("str %s, %s", i.src, i.dst)
}

// ------------ ldr ------------

type LdrInstr struct {
	dst Register
	src string
}

func NewLdrInstr(dst Register, src string) *LdrInstr {
	return &LdrInstr{dst: dst, src: src}
}
func (i *LdrInstr) ToArm() string {
	return fmt.Sprintf("ldr %s, %s", i.dst, i.src)
}

// ------------ ldr ------------

type RetInstr struct{}

func NewRetInstr() *RetInstr {
	return &RetInstr{}
}
func (i *RetInstr) ToArm() string {
	return "ret"
}
