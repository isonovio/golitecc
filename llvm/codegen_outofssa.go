package llvm

import (
	"fmt"
	"strings"
)

// ------------ function ------------

type OOSFunc struct {
	fn        *InternFunc
	instrs    []*OOSInstr
	registers []*OOSRegister
}

func NewOOSFunc(fn *InternFunc) *OOSFunc {
	return &OOSFunc{fn: fn, instrs: []*OOSInstr{}, registers: []*OOSRegister{}}
}
func (fn *OOSFunc) AddInstr(instr Instruction, block *Block) {
	fn.instrs = append(fn.instrs, NewOOSInstr(len(fn.instrs), instr, block))
}
func (fn *OOSFunc) ShowInstrs() string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s\n", fn.fn.FormatSig())
	for _, i := range fn.instrs {
		fmt.Fprintf(&out, "    L%d %d: %s\n", i.block.id, i.id, i.instr.ToLLVM())
	}
	return out.String()
}

// ------------ instruction ------------

type OOSInstr struct {
	id    int
	instr Instruction
	block *Block
}

func NewOOSInstr(id int, instr Instruction, block *Block) *OOSInstr {
	return &OOSInstr{id: id, instr: instr, block: block}
}

// ------------ out of ssa ------------

func (fn *InternFunc) OutOfSSA() *OOSFunc {
	oosFn := NewOOSFunc(fn)

	// generate mov pseudo instructions
	movs := map[*Block][]*MovInstr{}
	for _, b := range fn.blocks {
		movs[b] = []*MovInstr{}
	}
	for _, b := range fn.blocks {
		for _, i := range b.instrs {
			assignInstr, ok := i.(*AssignInstr)
			if !ok {
				break
			}
			phiInstr, ok := assignInstr.src.(*PhiInstr)
			if !ok {
				break
			}
			dst := assignInstr.dst
			for parent, src := range phiInstr.phi {
				movInstr := NewMovInstr(dst, src)
				movs[parent] = append(movs[parent], movInstr)
			}
		}
	}

	// linearize instructions
	for _, b := range fn.blocks {
		for _, i := range b.instrs {
			if assignInstr, ok := i.(*AssignInstr); ok {
				if _, ok := assignInstr.src.(*PhiInstr); ok {
					continue
				}
			}
			oosFn.AddInstr(i, b)
		}
		for _, i := range movs[b] {
			oosFn.AddInstr(i, b)
		}
		oosFn.AddInstr(b.terminator, b)
	}

	return oosFn
}

// ------------ mov ------------
// pseudo instruction

type MovInstr struct {
	dst *Value
	src *Value
}

func NewMovInstr(dst *Value, src *Value) *MovInstr {
	return &MovInstr{dst: dst, src: src}
}
func (i *MovInstr) ToLLVM() string {
	return fmt.Sprintf("[PSEUDO] %s = %s", i.dst.Val(), i.src.TypedVal())
}
func (i *MovInstr) RetType() Type {
	panic("mov is a pseudo instruction")
}
func (i *MovInstr) ResolveSSA(dst *Value, vars VarMap) (Instruction, bool) {
	panic("mov is a pseudo instruction")
}
