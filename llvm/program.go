package llvm

import (
	"fmt"
	"strings"
)

type Program struct {
	// clauses
	SourceFilename string
	TargetTriple   string
	Structs        map[string]*StructType
	GlobalVars     map[string]*GlobalVar
	StaticStrs     []*StaticStr
	InternFuncs    map[string]*InternFunc
	ExternFuncs    map[string]*ExternFunc

	// internal
	ScanFmtStr *StaticStr
}

func NewProgram(sourceFilename string, targetTriple string) *Program {
	p := &Program{
		SourceFilename: sourceFilename,
		TargetTriple:   targetTriple,
		Structs:        make(map[string]*StructType),
		GlobalVars:     make(map[string]*GlobalVar),
		StaticStrs:     make([]*StaticStr, 0),
		InternFuncs:    make(map[string]*InternFunc),
		ExternFuncs:    make(map[string]*ExternFunc),
		ScanFmtStr:     nil,
	}

	p.ScanFmtStr = p.AddStaticStr("%d")
	p.AddExternFunc(CMALLOC)
	p.AddExternFunc(CFREE)
	p.AddExternFunc(CPRINTF)
	p.AddExternFunc(CSCANF)

	return p
}
func (p *Program) OutputFilename() string {
	return p.SourceFilename + ".ll"
}
func (p *Program) GetStructType(id string) *StructType {
	// if defined, return type
	// if not defined, insert undefined type and return it
	if ty, ok := p.Structs[id]; ok {
		return ty
	}
	ty := NewStructType(id)
	p.Structs[id] = ty
	return ty
}
func (p *Program) AddGlobalVar(id string, ty Type) {
	v := NewGlobalVar(id, ty)
	p.GlobalVars[id] = v
}
func (p *Program) AddStaticStr(str string) *StaticStr {
	id := len(p.StaticStrs)
	p.StaticStrs = append(p.StaticStrs, NewStaticStr(id, str))
	return p.StaticStrs[id]
}
func (p *Program) AddExternFunc(fn *ExternFunc) {
	p.ExternFuncs[fn.id] = fn
}
func (p *Program) AddInterFunc(id string, retTy Type) *InternFunc {
	fn := &InternFunc{
		id:        id,
		retTy:     retTy,
		params:    make([]*Register, 0),
		localVars: make(map[string]*LocalVar),
		blocks:    make([]*Block, 0),
		registers: make([]*Register, 0),
	}
	p.InternFuncs[id] = fn
	return fn
}
func (p *Program) GetFunc(id string) Function {
	if fn, ok := p.ExternFuncs[id]; ok {
		return fn
	}
	if fn, ok := p.InternFuncs[id]; ok {
		return fn
	}
	return nil
}
func (p *Program) ToLLVM() string {
	var b strings.Builder

	b.WriteString("; Auto-Generated LLVM IR Code\n\n")
	b.WriteString(fmt.Sprintf("source_filename = \"%s\"\n", p.SourceFilename))
	b.WriteString(fmt.Sprintf("target triple = \"%s\"\n", p.TargetTriple))
	b.WriteString("\n")

	b.WriteString("; Type Definitions:\n")
	for _, s := range p.Structs {
		def := &DefStruct{s}
		b.WriteString(def.ToLLVM())
		b.WriteString("\n")
	}
	b.WriteString("\n")

	b.WriteString("; Global Variable Declarations:\n")
	for _, v := range p.GlobalVars {
		decl := &DeclGlobalVar{v}
		b.WriteString(decl.ToLLVM())
		b.WriteString("\n")
	}
	b.WriteString("\n")

	b.WriteString("; Static String Declarations:\n")
	for _, s := range p.StaticStrs {
		decl := &DeclStaticStr{s}
		b.WriteString(decl.ToLLVM())
		b.WriteString("\n")
	}
	b.WriteString("\n")

	b.WriteString("; Function Definitions:\n")
	for _, f := range p.InternFuncs {
		def := &DefFunc{f}
		b.WriteString(def.ToLLVM())
		b.WriteString("\n")
	}
	b.WriteString("\n")

	b.WriteString("; Function Declartions:\n")
	for _, f := range p.ExternFuncs {
		decl := &DeclFunc{f}
		b.WriteString(decl.ToLLVM())
		b.WriteString("\n")
	}

	return b.String()
}
