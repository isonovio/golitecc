package llvm

import (
	"fmt"
	"strings"
)

// ------------ function ------------

type OOSFunc struct {
	fn        *InternFunc
	blocks    []*OOSBlock
	registers []*OOSRegister
	numInstrs int
}

func NewOOSFunc(fn *InternFunc) *OOSFunc {
	return &OOSFunc{fn: fn, blocks: []*OOSBlock{}, registers: []*OOSRegister{}}
}
func (fn *OOSFunc) AddBlock(b *Block) *OOSBlock {
	blockStart := 0
	if len(fn.blocks) > 0 {
		blockStart = fn.blocks[len(fn.blocks)-1].end + 1
	}
	newBlock := NewOOSBlock(b, blockStart)
	fn.blocks = append(fn.blocks, newBlock)
	return newBlock
}
func (fn *OOSFunc) String() string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s\n", fn.fn.FormatSig())
	fmt.Fprintf(&out, "  Registers:\n")
	for _, reg := range fn.registers {
		fmt.Fprintf(&out, "    %8s: %4d -> %4d\n", reg.name, reg.start, reg.end)
	}
	for _, b := range fn.blocks {
		fmt.Fprintf(&out, "  L%d: %d -> %d\n", b.block.id, b.start, b.end)
		for _, i := range b.instrs {
			fmt.Fprintf(&out, "    %4d: %s\n", i.id, i.instr.ToLLVM())
		}
	}
	return out.String()
}

// ------------ block ------------

type OOSBlock struct {
	block  *Block
	instrs []*OOSInstr
	start  int
	end    int
}

func NewOOSBlock(b *Block, start int) *OOSBlock {
	return &OOSBlock{block: b, instrs: []*OOSInstr{}, start: start, end: start - 1}
}
func (b *OOSBlock) AddInstr(instr Instruction) {
	b.end++
	newInstr := NewOOSInstr(b.end, instr)
	b.instrs = append(b.instrs, newInstr)
}

// ------------ instruction ------------

type OOSInstr struct {
	id    int
	instr Instruction
}

func NewOOSInstr(id int, instr Instruction) *OOSInstr {
	return &OOSInstr{id: id, instr: instr}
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
		oosBlock := oosFn.AddBlock(b)
		for _, i := range b.instrs {
			if assignInstr, ok := i.(*AssignInstr); ok {
				if _, ok := assignInstr.src.(*PhiInstr); ok {
					continue
				}
			}
			oosBlock.AddInstr(i)
		}
		//for _, i := range movs[b] {
		//	oosBlock.AddInstr(i)
		//}
		oosBlock.AddInstr(b.terminator)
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
