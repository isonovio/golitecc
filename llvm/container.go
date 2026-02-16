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

type LlvmString interface {
	LLVMString() string
}

type TypeDeclLLVM struct {
	Name           string
	LLVMInvocation string
	Types          []string
}

func (decl *TypeDeclLLVM) LLVMString() string {
	return fmt.Sprintf("%s = type {%s}", decl.Name, RecursiveTypeDeclaration(decl.Types))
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

var I64 = &TypeDeclLLVM{"i64", "i64", nil}
var I32 = &TypeDeclLLVM{"i32", "i32", nil}
var I16 = &TypeDeclLLVM{"i16", "i16", nil}
var I8 = &TypeDeclLLVM{"i8", "i8", nil}
var I1 = &TypeDeclLLVM{"i1", "i1", nil}

func NewTypeDeclLLVM(structEntry *st.StructEntry) *TypeDeclLLVM {
	return &TypeDeclLLVM{fmt.Sprintf("%%struct.%s", structEntry.Name),
		ResolveInternalTypeInvocationName(structEntry.Name),
		ResolveTypeDeclLLVMFromSt(structEntry.Fields)}
}

func ResolveTypeDeclLLVMFromSt(i map[string]internal.Type) []string {
	var resolved []string

	for _, value := range i {
		switch value.String() {
		case internal.BOOL.String():
			resolved = append(resolved, I64.LLVMInvocation)
		case internal.INT.String():
			resolved = append(resolved, I64.LLVMInvocation)
		default:
			resolved = append(resolved, ResolveInternalTypeInvocationName(value.String()))
		}
	}
	return resolved
}

type ControlFlowGraph struct {
	SourceFilename string
	TargetTriplet  string

	TypeDeclarations map[string]*TypeDeclLLVM
}
