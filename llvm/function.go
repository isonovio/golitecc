package llvm

import (
	"fmt"
	"golite/arm"
	"golite/liveness"
	"strings"
)

type Function interface {
	Clause
	GetReturnType() Type
	FormatArgs() string
	GetBaseName() string
}

var RETURN_VAR = "_retval"

var CMALLOC = NewExternFunc("malloc", &Ptr{I8}, []Type{I32}, false)
var CFREE = NewExternFunc("free", VOID, []Type{&Ptr{I8}}, false)
var CPRINTF = NewExternFunc("printf", I32, []Type{&Ptr{I8}}, true)
var CSCANF = NewExternFunc("scanf", I32, []Type{&Ptr{I8}}, true)

// ------------ function: internal ------------

type InternFunc struct {
	id         string
	retTy      Type
	args       []*Value
	localVars  map[string]*Value // duplicates params
	blocks     []*Block
	entryBlock *Block

	registerCnt int
	livens      *liveness.LvenessStack
	instruction []*arm.Instruction
}

func (i *InternFunc) GetBaseName() string {
	return i.id
}

func NewInternFunc(id string, retTy Type, lveness *liveness.LvenessStack) *InternFunc {
	fn := &InternFunc{
		id:          id,
		retTy:       retTy,
		args:        make([]*Value, 0),
		localVars:   make(map[string]*Value),
		blocks:      make([]*Block, 0),
		livens:      lveness,
		entryBlock:  nil,
		registerCnt: 0,
	}
	entryBlock := fn.NewBlock()
	fn.entryBlock = entryBlock
	return fn
}
func (f *InternFunc) ToLLVM() string {
	return fmt.Sprintf("@%s", f.id)
}
func (f *InternFunc) GetReturnType() Type {
	return f.retTy
}
func (f *InternFunc) FormatArgs() string {
	params := make([]string, len(f.args))
	for i, param := range f.args {
		params[i] = param.Type().ToLLVM()
	}
	return strings.Join(params, ", ")
}
func (f *InternFunc) FormatSig() string {
	args := make([]string, len(f.args))
	for i, arg := range f.args {
		args[i] = arg.TypedVal()
	}
	return fmt.Sprintf("%s %s(%s)",
		f.retTy.ToLLVM(),
		f.ToLLVM(),
		strings.Join(args, ", "),
	)
}
func (f *InternFunc) NewRegister(ty Type) *Value {
	f.registerCnt += 1
	val := fmt.Sprintf("%%.r%d", f.registerCnt)
	return NewValue(ty, val)
}
func (f *InternFunc) NewBlock() *Block {
	id := len(f.blocks)
	f.blocks = append(f.blocks, NewBlock(id))
	return f.blocks[id]
}
func (f *InternFunc) GetEntryBlock() *Block {
	return f.entryBlock
}
func (f *InternFunc) AddParam(id string, ty Type) (*Value, *Value) {
	argName := fmt.Sprintf("%%.%s", id)
	arg := NewValue(ty, argName)
	f.args = append(f.args, arg)

	localName := fmt.Sprintf("%%%s", id)
	localTy := NewPtrType(ty)
	local := NewValue(localTy, localName)
	f.localVars[id] = local

	return arg, local
}
func (f *InternFunc) AddLocalVar(id string, ty Type) *Value {
	localName := fmt.Sprintf("%%%s", id)
	localTy := NewPtrType(ty)
	local := NewValue(localTy, localName)
	f.localVars[id] = local
	return local
}
func (f *InternFunc) GetVar(id string, m *Module) *Value {
	if v, ok := f.localVars[id]; ok {
		return v
	}
	if v, ok := m.GlobalVars[id]; ok {
		return v
	}
	panic("variable not found")
}
func (f *InternFunc) GetStackPointerGrowthSize() int {
	overflow := len(f.localVars) % 2
	return (len(f.localVars) + overflow) * 8
}

// ------------ clause: define function ------------

type DefFunc struct {
	f *InternFunc
}

func (d *DefFunc) ToLLVM() string {
	var b strings.Builder

	fmt.Fprintf(&b, "define %s {\n", d.f.FormatSig())

	for _, block := range d.f.blocks {
		def := &DefBlock{block}
		b.WriteString(def.ToLLVM())
	}
	b.WriteString("}")

	return b.String()
}

// ------------ block ------------

type Block struct {
	id         int
	instrs     []Instruction
	terminator Instruction
	parents    []*Block
	children   []*Block
}

func NewBlock(id int) *Block {
	return &Block{
		id:         id,
		instrs:     []Instruction{},
		terminator: nil,
		parents:    []*Block{},
		children:   []*Block{},
	}
}
func (b *Block) ToLLVM() string {
	return fmt.Sprintf("%%L%d", b.id)
}
func (b *Block) ToLabel() string {
	return fmt.Sprintf("L%d", b.id)
}
func (b *Block) AddInstr(i Instruction) {
	b.instrs = append(b.instrs, i)
}
func (b *Block) SetTerminator(i Instruction) {
	if b.terminator != nil {
		panic("block already has terminator")
	}
	b.terminator = i
}
func (b *Block) AddChild(child *Block) {
	b.children = append(b.children, child)
	child.parents = append(child.parents, b)
}

// ------------ clause: define block ------------

type DefBlock struct {
	b *Block
}

func (d *DefBlock) ToLLVM() string {
	var b strings.Builder
	fmt.Fprintf(&b, "  %s:\n", d.b.ToLabel())
	for _, instr := range d.b.instrs {
		fmt.Fprintf(&b, "    %s\n", instr.ToLLVM())
	}
	if d.b.terminator == nil {
		fmt.Fprintf(&b, "NOTERMINATOR\n")
	} else {
		fmt.Fprintf(&b, "    %s\n", d.b.terminator.ToLLVM())
	}
	return b.String()
}

// ------------ function: external ------------

type ExternFunc struct {
	id                string
	retTy             Type
	paramsTy          []Type
	hasTrailingParams bool
}

func (f *ExternFunc) GetBaseName() string {
	return f.id
}

func NewExternFunc(id string, retTy Type, paramsTy []Type, hasTrailingParams bool) *ExternFunc {
	return &ExternFunc{
		id:                id,
		retTy:             retTy,
		paramsTy:          paramsTy,
		hasTrailingParams: hasTrailingParams,
	}
}
func (f *ExternFunc) ToLLVM() string {
	return fmt.Sprintf("@%s", f.id)
}
func (f *ExternFunc) GetReturnType() Type {
	return f.retTy
}
func (f *ExternFunc) FormatArgs() string {
	params := make([]string, len(f.paramsTy))
	for i, param := range f.paramsTy {
		params[i] = param.ToLLVM()
	}
	if f.hasTrailingParams {
		params = append(params, "...")
	}
	return strings.Join(params, ", ")
}

// ------------ clause: declare function ------------

type DeclFunc struct {
	f *ExternFunc
}

func (d *DeclFunc) ToLLVM() string {
	return fmt.Sprintf("declare %s %s(%s)", d.f.retTy.ToLLVM(), d.f.ToLLVM(), d.f.FormatArgs())
}
