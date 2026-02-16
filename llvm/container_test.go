package llvm

import (
	"golite/internal"
	"golite/st"
	"testing"
)

func TestResolveInternalTypeInvocationName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "lowercase", input: "foo", expected: "%struct.foo*"},
		{name: "uppercase", input: "Foo", expected: "%struct.foo*"},
		{name: "mixed", input: "MyStruct", expected: "%struct.mystruct*"},
		{name: "empty", input: "", expected: "%struct.*"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ResolveInternalTypeInvocationName(tt.input); got != tt.expected {
				t.Fatalf("ResolveInternalTypeInvocationName(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestBuiltInDeclLLVMStrings(t *testing.T) {
	tests := []struct {
		name     string
		decl     *BuiltInDecl
		expected string
	}{
		{name: "i64", decl: I64, expected: "i64"},
		{name: "i32", decl: I32, expected: "i32"},
		{name: "i16", decl: I16, expected: "i16"},
		{name: "i8", decl: I8, expected: "i8"},
		{name: "i1", decl: I1, expected: "i1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.decl.LLVMDeclaration(); got != tt.expected {
				t.Fatalf("LLVMDeclaration() = %q, want %q", got, tt.expected)
			}
			if got := tt.decl.LLVMInvocation(); got != tt.expected {
				t.Fatalf("LLVMInvocation() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestRecursiveTypeDeclaration(t *testing.T) {
	tests := []struct {
		name     string
		types    []string
		expected string
	}{
		{name: "empty", types: []string{}, expected: ""},
		{name: "one", types: []string{"i64"}, expected: "i64, \b\b"},
		{name: "two", types: []string{"i64", "i32"}, expected: "i64, i32, \b\b"},
		{name: "struct", types: []string{"%struct.point*"}, expected: "%struct.point*, \b\b"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RecursiveTypeDeclaration(tt.types); got != tt.expected {
				t.Fatalf("RecursiveTypeDeclaration(%v) = %q, want %q", tt.types, got, tt.expected)
			}
		})
	}
}

func TestResolveTypeDeclLLVMFromSt(t *testing.T) {
	structType := internal.GetStructType("Node")
	tests := []struct {
		name     string
		input    internal.Type
		expected string
	}{
		{name: "int", input: internal.INT, expected: "i64"},
		{name: "bool", input: internal.BOOL, expected: "i64"},
		{name: "struct", input: structType, expected: "%struct.node*"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ResolveTypeDeclLLVMFromSt(tt.input); got != tt.expected {
				t.Fatalf("ResolveTypeDeclLLVMFromSt(%q) = %q, want %q", tt.input.String(), got, tt.expected)
			}
		})
	}
}

func TestResolveTypesDeclLLVMFromSt(t *testing.T) {
	fields := map[string]internal.Type{
		"x":    internal.INT,
		"y":    internal.INT,
		"flag": internal.BOOL,
		"node": internal.GetStructType("Node"),
	}

	got := ResolveTypesDeclLLVMFromSt(fields)
	counts := map[string]int{}
	for _, ty := range got {
		counts[ty]++
	}

	expected := map[string]int{
		"i64":            3,
		"%struct.*node*": 1,
	}

	for ty, count := range expected {
		if counts[ty] != count {
			t.Fatalf("ResolveTypesDeclLLVMFromSt count for %q = %d, want %d", ty, counts[ty], count)
		}
	}
}

func TestStructDeclLLVMStrings(t *testing.T) {
	structEntry := &st.StructEntry{
		Name: "Point",
		Fields: map[string]internal.Type{
			"x": internal.INT,
			"y": internal.INT,
		},
	}
	decl := NewTypeDeclLLVM(structEntry)

	if decl.formattedName != "%struct.Point" {
		t.Fatalf("formattedName = %q, want %q", decl.formattedName, "%struct.Point")
	}

	declaration := "%struct.Point = type {i64, i64, \b\b}"
	if got := decl.LLVMDeclaration(); got != declaration {
		t.Fatalf("LLVMDeclaration() = %q, want %q", got, declaration)
	}

	if got := decl.LLVMInvocation(); got != declaration {
		t.Fatalf("LLVMInvocation() = %q, want %q", got, declaration)
	}
}

func TestGlobalVariableLLVMStrings(t *testing.T) {
	entry := st.VarEntry{Name: "count", Ty: internal.INT}
	global := NewGlobalVariable(entry, "0")

	if got := global.LLVMInvocation(); got != "@count" {
		t.Fatalf("LLVMInvocation() = %q, want %q", got, "@count")
	}

	if got := global.LLVMDeclaration(); got != "@count = common global i64 0" {
		t.Fatalf("LLVMDeclaration() = %q, want %q", got, "@count = common global i64 0")
	}
}

func TestLLVMAccessorSatisfaction(t *testing.T) {
	var _ LLVMAccessor = I64
	var _ LLVMAccessor = &StructDecl{}
	var _ LLVMAccessor = &GlobalVariable{}
}
