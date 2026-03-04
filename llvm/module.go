package llvm

import (
	"fmt"
	"golite/arm"
	"golite/liveness"
	"strings"
)

type Module struct {
	// clauses
	SourceFilename string
	TargetTriple   string
	Structs        map[string]*StructType
	GlobalVars     map[string]*Value
	StaticStrs     []*StaticStr
	InternFuncs    map[string]*InternFunc
	ExternFuncs    map[string]*ExternFunc

	LivenessStack *liveness.LvenessStack

	// internal
	ScanFmtStr *Value
	ScanAddr   *Value
}

func NewModule(sourceFilename string, targetTriple string) *Module {
	p := &Module{
		SourceFilename: sourceFilename,
		TargetTriple:   targetTriple,
		Structs:        make(map[string]*StructType),
		GlobalVars:     make(map[string]*Value),
		StaticStrs:     make([]*StaticStr, 0),
		InternFuncs:    make(map[string]*InternFunc),
		ExternFuncs:    make(map[string]*ExternFunc),
		LivenessStack:  liveness.NewLvenessStack(),
		ScanFmtStr:     nil,
		ScanAddr:       nil,
	}

	p.ScanFmtStr = p.AddStaticStr("%d")
	p.ScanAddr = p.AddGlobalVar(".scan", I64)
	p.AddExternFunc(CMALLOC)
	p.AddExternFunc(CFREE)
	p.AddExternFunc(CPRINTF)
	p.AddExternFunc(CSCANF)

	return p
}
func (m *Module) OutputFilename() string {
	return m.SourceFilename + ".ll"
}
func (m *Module) GetStructType(id string) *StructType {
	// if defined, return type
	// if not defined, insert undefined type and return it
	if ty, ok := m.Structs[id]; ok {
		return ty
	}
	ty := NewStructType(id)
	m.Structs[id] = ty
	return ty
}
func (m *Module) AddGlobalVar(id string, ty Type) *Value {
	val := fmt.Sprintf("@%s", id)
	ptrTy := NewPtrType(ty)
	v := NewValue(ptrTy, val)
	m.GlobalVars[id] = v
	return v
}
func (m *Module) AddStaticStr(str string) *Value {
	id := len(m.StaticStrs)
	m.StaticStrs = append(m.StaticStrs, NewStaticStr(id, str))
	return m.StaticStrs[id].ptr
}
func (m *Module) AddExternFunc(fn *ExternFunc) {
	m.ExternFuncs[fn.id] = fn
}
func (m *Module) AddInternFunc(id string, retTy Type) *InternFunc {
	fn := NewInternFunc(id, retTy, m.LivenessStack)
	m.InternFuncs[id] = fn
	return fn
}
func (m *Module) GetFunc(id string) Function {
	if fn, ok := m.ExternFuncs[id]; ok {
		return fn
	}
	if fn, ok := m.InternFuncs[id]; ok {
		return fn
	}
	return nil
}
func (m *Module) ToLLVM() string {
	var b strings.Builder

	b.WriteString("; Auto-Generated LLVM IR Code\n\n")
	fmt.Fprintf(&b, "source_filename = \"%s\"\n", m.SourceFilename)
	fmt.Fprintf(&b, "target triple = \"%s\"\n", m.TargetTriple)
	b.WriteString("\n")

	b.WriteString("; Type Definitions:\n")
	for _, s := range m.Structs {
		def := &DefStruct{s}
		b.WriteString(def.ToLLVM())
		b.WriteString("\n")
	}
	b.WriteString("\n")

	b.WriteString("; Global Variable Declarations:\n")
	for _, v := range m.GlobalVars {
		decl := &DeclGlobalVar{v}
		b.WriteString(decl.ToLLVM())
		b.WriteString("\n")
	}
	b.WriteString("\n")

	b.WriteString("; Static String Declarations:\n")
	for _, s := range m.StaticStrs {
		b.WriteString(s.Declare() + "\n")
	}
	b.WriteString("\n")

	b.WriteString("; Function Definitions:\n")
	for _, f := range m.InternFuncs {
		def := &DefFunc{f}
		b.WriteString(def.ToLLVM())
		b.WriteString("\n")
	}
	b.WriteString("\n")

	b.WriteString("; Function Declarations:\n")
	for _, f := range m.ExternFuncs {
		decl := &DeclFunc{f}
		b.WriteString(decl.ToLLVM())
		b.WriteString("\n")
	}

	return b.String()
}

func (m *Module) ToArm(filename string) *arm.Program {
	arm_program := arm.NewProgram(filename)

	for _, glovalVar := range m.GlobalVars {
		if glovalVar.Val() != "@.scan" {
			arm_program.AddGlobalVariable(arm.NewGlobalVariable(glovalVar.Val()))
		}
	}

	for _, staticString := range m.StaticStrs {
		arm_staticString := arm.NewStaticString(staticString.CString(), m.LivenessStack.GetNextStaticStringPostfix())
		m.LivenessStack.AddStaticString(arm_staticString)
		arm_program.AddStaticString(arm_staticString)
	}

	for _, function := range m.InternFuncs {
		arm_program.AddFunction(function.ToArm())
	}

	return arm_program
}
