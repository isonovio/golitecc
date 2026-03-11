package llvm

import (
	"fmt"
	"golite/arm"
	"slices"
	"strings"
)

// ------------ function ------------

type OOSFunc struct {
	fn        *InternFunc
	blocks    []*OOSBlock
	registers map[string]*OOSRegister
	spill     int
	usedRegs  map[arm.Register]bool
}

func NewOOSFunc(fn *InternFunc) *OOSFunc {
	return &OOSFunc{fn: fn, blocks: []*OOSBlock{}, registers: map[string]*OOSRegister{}, spill: 0, usedRegs: map[arm.Register]bool{}}
}

func (fn *OOSFunc) InsertRegister(key string, val *OOSRegister) {
	fn.registers[key] = val
}

// ReverseRegisterLookup
// Takes an armRegister and gets the OOSRegister.
func (fn *OOSFunc) ReverseRegisterLookup(armRegister arm.Register) *OOSRegister {
	for _, oosReg := range fn.registers {
		if oosReg.physical == armRegister {
			return oosReg
		}
	}
	panic("no register found")
}
func (fn *OOSFunc) RegisterLookup(llvmRegister string) *OOSRegister {
	for llvmReg, oosReg := range fn.registers {
		if llvmReg == llvmRegister {
			return oosReg
		}
	}
	panic("no register found")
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
	for _, reg := range fn.RegistersSortedByStart() {
		fmt.Fprintf(&out, "    %8s: %4d -> %4d | ", reg.name, reg.start, reg.end)
		if reg.spillOffset == -1 {
			fmt.Fprintf(&out, "%s\n", reg.physical)
		} else {
			fmt.Fprintf(&out, "SPILL %d\n", reg.spillOffset)
		}
	}
	for _, b := range fn.blocks {
		fmt.Fprintf(&out, "  L%d: %d -> %d\n", b.block.id, b.start, b.end)
		for _, i := range b.instrs {
			fmt.Fprintf(&out, "    %4d: %s\n", i.id, i.instr.ToLLVM())
		}
	}
	return out.String()
}
func (fn *OOSFunc) RegistersSortedByStart() []*OOSRegister {
	registers := make([]*OOSRegister, 0, len(fn.registers))
	for _, reg := range fn.registers {
		registers = append(registers, reg)
	}
	slices.SortFunc(registers, func(a, b *OOSRegister) int { return a.start - b.start })
	return registers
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

type OOSBlockInstrIterator struct {
	index    int
	size     int
	oosBlock *OOSBlock
}

func NewOOSBlockInstrIterator(oosBlock *OOSBlock) *OOSBlockInstrIterator {
	return &OOSBlockInstrIterator{
		index:    0,
		oosBlock: oosBlock,
		size:     len(oosBlock.instrs),
	}
}

// Next
// Gets the next element in the list.
func (i *OOSBlockInstrIterator) Next() *OOSInstr {
	ii := i.index
	i.index++
	return i.oosBlock.instrs[ii]
}

// HasNext
// Check if their is another element in the list to pull
func (i *OOSBlockInstrIterator) HasNext() bool {
	return i.index < i.size
}

// Peak
// Returns the next instruction.  Does not check if it exists.
func (i *OOSBlockInstrIterator) Peak() *OOSInstr {
	return i.oosBlock.instrs[i.index+1]
}

// ------------ instruction ------------

type OOSInstr struct {
	id    int
	instr Instruction
}

func NewOOSInstr(id int, instr Instruction) *OOSInstr {
	return &OOSInstr{id: id, instr: instr}
}

// ------------ register ------------

type OOSRegister struct {
	name        string
	start       int // -1 for at function start
	end         int // -1 for not used
	physical    arm.Register
	spillOffset int // 0-indexing, -1 for not spilling
}

func NewOOSRegister(name string, start, end int) *OOSRegister {
	return &OOSRegister{name: name, start: start, end: end, physical: arm.X10, spillOffset: -1}
}
func (r OOSRegister) String() string {
	return fmt.Sprintf("register: {name: %s, physical: %s(%d), start: %d, end: %d}",
		r.name,
		r.physical.Val(),
		r.spillOffset,
		r.start,
		r.end)
}
