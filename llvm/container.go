package llvm

import (
	"fmt"
	"golite/internal"
	"golite/st"
	"strings"
)

func ResolveInternalTypeInvocationName(name string) string {
	return fmt.Sprintf("%%struct.%s*", strings.ToLower(name))
}

type LLVMAccessor interface {
	LLVMDeclaration() string //What you call to write type
	LLVMInvocation() string  //What you call to write type
}

type StructDecl struct {
	StructEntry   *st.StructEntry
	formattedName string
	Types         []string
}

type BuiltInDecl struct {
	llvmName string
}

var I64 = &BuiltInDecl{"i64"}
var I32 = &BuiltInDecl{"i32"}
var I16 = &BuiltInDecl{"i16"}
var I8 = &BuiltInDecl{"i8"}
var I1 = &BuiltInDecl{"i1"}

func (d *BuiltInDecl) LLVMDeclaration() string {
	return d.llvmName
}

func (d *BuiltInDecl) LLVMInvocation() string {
	return d.llvmName
}

func (d *StructDecl) LLVMDeclaration() string {
	return fmt.Sprintf("%s = type {%s}", d.formattedName, RecursiveTypeDeclaration(d.Types))
}

func (d *StructDecl) LLVMInvocation() string {
	return fmt.Sprintf("%s = type {%s}", d.formattedName, RecursiveTypeDeclaration(d.Types))
}

func NewTypeDeclLLVM(structEntry *st.StructEntry) *StructDecl {
	return &StructDecl{structEntry, fmt.Sprintf("%%struct.%s", structEntry.Name),
		ResolveTypesDeclLLVMFromSt(structEntry.Fields)}
}

func RecursiveTypeDeclaration(types []string) string {
	var result string
	for _, t := range types {
		result += t + ", "
	}
	if len(types) > 0 {
		result += "\b\b"
	}
	return result
}

func ResolveTypeDeclLLVMFromSt(value internal.Type) string {
	switch value.String() {
	case internal.BOOL.String():
		return I64.LLVMInvocation()
	case internal.INT.String():
		return I64.LLVMInvocation()
	default:
		return ResolveInternalTypeInvocationName(value.String()[1:])
	}
}

func ResolveTypesDeclLLVMFromSt(i map[string]internal.Type) []string {
	var resolved []string
	for _, value := range i {
		resolved = append(resolved, ResolveTypeDeclLLVMFromSt(value))
	}
	return resolved
}

type GlobalVariable struct {
	variableEntry st.VarEntry
	formattedName string
	ty            string
	value         string
}

func (v *GlobalVariable) LLVMDeclaration() string {
	return fmt.Sprintf("%s = common global %s %s", v.formattedName, v.ty, v.value)
}

func (v *GlobalVariable) LLVMInvocation() string {
	return v.formattedName
}

func NewGlobalVariable(variableEntry st.VarEntry, value string) *GlobalVariable {
	return &GlobalVariable{variableEntry, fmt.Sprintf("@%s", variableEntry.Name),
		ResolveTypeDeclLLVMFromSt(variableEntry.Ty), value}
}

type ControlFlowGraph struct {
	SourceFilename string
	TargetTriplet  string

	TypeDeclarations     map[string]*LLVMAccessor
	VariableDeclarations map[string]*LLVMAccessor
}
