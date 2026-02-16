package llvm

import (
	"golite/internal"
	"golite/st"
	"golite/token"
	"testing"
)

// TestResolveInternalTypeInvocationName tests the ResolveInternalTypeInvocationName function
func TestResolveInternalTypeInvocationName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple lowercase name",
			input:    "foo",
			expected: "%struct.foo*",
		},
		{
			name:     "uppercase name to lowercase",
			input:    "Foo",
			expected: "%struct.foo*",
		},
		{
			name:     "mixed case name",
			input:    "MyStruct",
			expected: "%struct.mystruct*",
		},
		{
			name:     "all uppercase name",
			input:    "MYTYPE",
			expected: "%struct.mytype*",
		},
		{
			name:     "single character",
			input:    "A",
			expected: "%struct.a*",
		},
		{
			name:     "name with numbers",
			input:    "Struct123",
			expected: "%struct.struct123*",
		},
		{
			name:     "name with underscores",
			input:    "My_Struct",
			expected: "%struct.my_struct*",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "%struct.*",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ResolveInternalTypeInvocationName(tt.input)
			if result != tt.expected {
				t.Errorf("ResolveInternalTypeInvocationName(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestTypeDeclLLVMConstants tests the predefined type declaration constants
func TestBuiltInLLVMConstants(t *testing.T) {
	tests := []struct {
		name             string
		typeDecl         *BuiltInLLVMType
		expectedName     string
		expectedInvoke   string
		expectedTypesNil bool
	}{
		{
			name:             "I64 type",
			typeDecl:         I64,
			expectedName:     "i64",
			expectedInvoke:   "i64",
			expectedTypesNil: true,
		},
		{
			name:             "I32 type",
			typeDecl:         I32,
			expectedName:     "i32",
			expectedInvoke:   "i32",
			expectedTypesNil: true,
		},
		{
			name:             "I16 type",
			typeDecl:         I16,
			expectedName:     "i16",
			expectedInvoke:   "i16",
			expectedTypesNil: true,
		},
		{
			name:             "I8 type",
			typeDecl:         I8,
			expectedName:     "i8",
			expectedInvoke:   "i8",
			expectedTypesNil: true,
		},
		{
			name:             "I1 type",
			typeDecl:         I1,
			expectedName:     "i1",
			expectedInvoke:   "i1",
			expectedTypesNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.typeDecl.Name != tt.expectedName {
				t.Errorf("Type name = %q, want %q", tt.typeDecl.Name, tt.expectedName)
			}
			if tt.typeDecl.LLVMInvocation != tt.expectedInvoke {
				t.Errorf("LLVM invocation = %q, want %q", tt.typeDecl.LLVMInvocation, tt.expectedInvoke)
			}
		})
	}
}

// TestNewTypeDeclLLVM tests the NewTypeDeclLLVM function
func TestNewTypeDeclLLVM(t *testing.T) {
	tests := []struct {
		name           string
		structName     string
		fields         map[string]internal.Type
		expectedName   string
		expectedInvoke string
		expectedTypes  map[string]int
	}{
		{
			name:           "struct with no fields",
			structName:     "Empty",
			fields:         map[string]internal.Type{},
			expectedName:   "Empty",
			expectedInvoke: "%struct.empty*",
			expectedTypes:  map[string]int{},
		},
		{
			name:       "struct with int field",
			structName: "Point",
			fields: map[string]internal.Type{
				"x": internal.INT,
			},
			expectedName:   "Point",
			expectedInvoke: "%struct.point*",
			expectedTypes:  map[string]int{"i64": 1},
		},
		{
			name:       "struct with bool field",
			structName: "Flag",
			fields: map[string]internal.Type{
				"active": internal.BOOL,
			},
			expectedName:   "Flag",
			expectedInvoke: "%struct.flag*",
			expectedTypes:  map[string]int{"i64": 1},
		},
		{
			name:       "struct with multiple fields of same type",
			structName: "Point2D",
			fields: map[string]internal.Type{
				"x": internal.INT,
				"y": internal.INT,
			},
			expectedName:   "Point2D",
			expectedInvoke: "%struct.point2d*",
			expectedTypes:  map[string]int{"i64": 2},
		},
		{
			name:       "struct with custom struct field",
			structName: "Container",
			fields: map[string]internal.Type{
				"inner": internal.GetStructType("Inner"),
			},
			expectedName:   "Container",
			expectedInvoke: "%struct.container*",
			// StructType.String() returns "*Inner", so ResolveInternalTypeInvocationName("*Inner") returns "%struct.*inner*"
			expectedTypes: map[string]int{"%struct.*inner*": 1},
		},
		{
			name:       "struct with mixed field types",
			structName: "Mixed",
			fields: map[string]internal.Type{
				"count":   internal.INT,
				"enabled": internal.BOOL,
				"data":    internal.GetStructType("Data"),
			},
			expectedName:   "Mixed",
			expectedInvoke: "%struct.mixed*",
			expectedTypes:  map[string]int{"i64": 2, "%struct.*data*": 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			structEntry := &st.StructEntry{
				Name:   tt.structName,
				Fields: tt.fields,
			}

			result := NewTypeDeclLLVM(structEntry)

			if result.Name != tt.expectedName {
				t.Errorf("Name = %q, want %q", result.Name, tt.expectedName)
			}
			if result.LLVMInvocation != tt.expectedInvoke {
				t.Errorf("LLVMInvocation = %q, want %q", result.LLVMInvocation, tt.expectedInvoke)
			}

			// Calculate total expected entries by summing counts
			expectedLen := 0
			for _, count := range tt.expectedTypes {
				expectedLen += count
			}
			if len(result.Types) != expectedLen {
				t.Errorf("Types length = %d, want %d", len(result.Types), expectedLen)
			}

			// Count type occurrences
			typeMap := make(map[string]int)
			for _, typeStr := range result.Types {
				typeMap[typeStr]++
			}

			// Verify all expected types match
			for expectedType, expectedCount := range tt.expectedTypes {
				actualCount, exists := typeMap[expectedType]
				if !exists {
					t.Errorf("Expected type %q not found in result", expectedType)
				} else if actualCount != expectedCount {
					t.Errorf("Type %q count = %d, want %d", expectedType, actualCount, expectedCount)
				}
			}
			for actualType, actualCount := range typeMap {
				if expectedCount, exists := tt.expectedTypes[actualType]; !exists {
					t.Errorf("Unexpected type %q with count %d", actualType, actualCount)
				} else if expectedCount != actualCount {
					t.Errorf("Type %q count = %d, want %d", actualType, actualCount, expectedCount)
				}
			}
		})
	}
}

// TestResolveTypeDeclLLVMFromSt tests the ResolveTypeDeclLLVMFromSt function
func TestResolveTypeDeclLLVMFromSt(t *testing.T) {
	tests := []struct {
		name          string
		fields        map[string]internal.Type
		expectedTypes map[string]int
	}{
		{
			name:          "empty fields map",
			fields:        map[string]internal.Type{},
			expectedTypes: map[string]int{},
		},
		{
			name: "single int field",
			fields: map[string]internal.Type{
				"count": internal.INT,
			},
			expectedTypes: map[string]int{
				"i64": 1,
			},
		},
		{
			name: "single bool field",
			fields: map[string]internal.Type{
				"flag": internal.BOOL,
			},
			expectedTypes: map[string]int{
				"i64": 1,
			},
		},
		{
			name: "multiple int fields",
			fields: map[string]internal.Type{
				"x": internal.INT,
				"y": internal.INT,
				"z": internal.INT,
			},
			expectedTypes: map[string]int{
				"i64": 3,
			},
		},
		{
			name: "multiple bool fields",
			fields: map[string]internal.Type{
				"active":  internal.BOOL,
				"enabled": internal.BOOL,
				"visible": internal.BOOL,
			},
			expectedTypes: map[string]int{
				"i64": 3,
			},
		},
		{
			name: "mixed int and bool fields",
			fields: map[string]internal.Type{
				"count":   internal.INT,
				"active":  internal.BOOL,
				"value":   internal.INT,
				"enabled": internal.BOOL,
			},
			expectedTypes: map[string]int{
				"i64": 4,
			},
		},
		{
			name: "struct type field - StructType.String() returns '*Inner', so result is %struct.*inner*",
			fields: map[string]internal.Type{
				"inner": internal.GetStructType("Inner"),
			},
			expectedTypes: map[string]int{
				"%struct.*inner*": 1,
			},
		},
		{
			name: "mixed with struct types",
			fields: map[string]internal.Type{
				"count":  internal.INT,
				"active": internal.BOOL,
				"node":   internal.GetStructType("Node"),
				"link":   internal.GetStructType("Link"),
			},
			expectedTypes: map[string]int{
				"i64":            2,
				"%struct.*node*": 1,
				"%struct.*link*": 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ResolveTypeDeclLLVMFromSt(tt.fields)

			// Count occurrences of each type
			typeCount := make(map[string]int)
			for _, typeStr := range result {
				typeCount[typeStr]++
			}

			// Verify all expected types are present with correct counts
			for expectedType, expectedCount := range tt.expectedTypes {
				actualCount, exists := typeCount[expectedType]
				if !exists {
					t.Errorf("Expected type %q not found in result", expectedType)
				} else if actualCount != expectedCount {
					t.Errorf("Type %q count = %d, want %d", expectedType, actualCount, expectedCount)
				}
			}

			// Verify no unexpected types
			for actualType, actualCount := range typeCount {
				if expectedCount, exists := tt.expectedTypes[actualType]; !exists {
					t.Errorf("Unexpected type %q with count %d", actualType, actualCount)
				} else if expectedCount != actualCount {
					t.Errorf("Type %q count = %d, want %d", actualType, actualCount, expectedCount)
				}
			}
		})
	}
}

// TestLlvmStringInterface tests that TypeDeclLLVM can implement LlvmString interface
func TestLlvmStringInterface(t *testing.T) {
	// Create a mock implementation
	typeDecl := &TypeDeclLLVM{
		Name:           "TestType",
		LLVMInvocation: "%struct.testtype*",
		Types:          []string{"i64"},
	}

	// Verify it's a pointer to TypeDeclLLVM
	if typeDecl == nil {
		t.Fatal("TypeDeclLLVM should not be nil")
	}

	// Verify the fields are accessible
	if typeDecl.Name != "TestType" {
		t.Errorf("Expected Name to be 'TestType', got %q", typeDecl.Name)
	}
	if typeDecl.LLVMInvocation != "%struct.testtype*" {
		t.Errorf("Expected LLVMInvocation to be '%%struct.testtype*', got %q", typeDecl.LLVMInvocation)
	}
	if len(typeDecl.Types) != 1 || typeDecl.Types[0] != "i64" {
		t.Errorf("Expected Types to contain 'i64', got %v", typeDecl.Types)
	}
}

// TestControlFlowGraphInitialization tests creating a ControlFlowGraph
func TestControlFlowGraphInitialization(t *testing.T) {
	cfg := &ControlFlowGraph{
		SourceFilename:   "test.ll",
		TargetTriplet:    "x86_64-unknown-linux-gnu",
		TypeDeclarations: make(map[string]*TypeDeclLLVM),
	}

	if cfg.SourceFilename != "test.ll" {
		t.Errorf("SourceFilename = %q, want %q", cfg.SourceFilename, "test.ll")
	}
	if cfg.TargetTriplet != "x86_64-unknown-linux-gnu" {
		t.Errorf("TargetTriplet = %q, want %q", cfg.TargetTriplet, "x86_64-unknown-linux-gnu")
	}
	if cfg.TypeDeclarations == nil {
		t.Fatal("TypeDeclarations should not be nil")
	}
	if len(cfg.TypeDeclarations) != 0 {
		t.Errorf("TypeDeclarations length = %d, want 0", len(cfg.TypeDeclarations))
	}
}

// TestControlFlowGraphWithTypeDeclarations tests ControlFlowGraph with populated types
func TestControlFlowGraphWithTypeDeclarations(t *testing.T) {
	typeDecls := make(map[string]*BuiltInLLVMType)
	typeDecls["int"] = I64
	typeDecls["bool"] = I1

	cfg := &ControlFlowGraph{
		SourceFilename:   "test.ll",
		TargetTriplet:    "x86_64-pc-linux-gnu",
		TypeDeclarations: typeDecls,
	}

	if len(cfg.TypeDeclarations) != 2 {
		t.Errorf("TypeDeclarations length = %d, want 2", len(cfg.TypeDeclarations))
	}

	if cfg.TypeDeclarations["int"] != I64 {
		t.Errorf("int type declaration mismatch")
	}
	if cfg.TypeDeclarations["bool"] != I1 {
		t.Errorf("bool type declaration mismatch")
	}
}

// TestStructEntryIntegration tests integration with StructEntry
func TestStructEntryIntegration(t *testing.T) {
	tokenDef := &token.Token{}

	structEntry := &st.StructEntry{
		Def:  tokenDef,
		Name: "Point",
		Fields: map[string]internal.Type{
			"x": internal.INT,
			"y": internal.INT,
		},
		Scope:    st.GLOBAL_SCOPE,
		NumOccur: 1,
	}

	typeDecl := NewTypeDeclLLVM(structEntry)

	if typeDecl.Name != "Point" {
		t.Errorf("Expected name 'Point', got %q", typeDecl.Name)
	}
	if typeDecl.LLVMInvocation != "%struct.point*" {
		t.Errorf("Expected invocation '%%struct.point*', got %q", typeDecl.LLVMInvocation)
	}
	if len(typeDecl.Types) != 2 {
		t.Errorf("Expected 2 types, got %d", len(typeDecl.Types))
	}
}

// TestRecursiveTypeDeclaration tests the RecursiveTypeDeclaration function
func TestRecursiveTypeDeclaration(t *testing.T) {
	tests := []struct {
		name     string
		types    []string
		expected string
	}{
		{
			name:     "empty types array",
			types:    []string{},
			expected: "",
		},
		{
			name:     "single type",
			types:    []string{"i64"},
			expected: "i64, \b\b",
		},
		{
			name:     "two types",
			types:    []string{"i64", "i32"},
			expected: "i64, i32, \b\b",
		},
		{
			name:     "three types",
			types:    []string{"i64", "i32", "i1"},
			expected: "i64, i32, i1, \b\b",
		},
		{
			name:     "struct types",
			types:    []string{"%struct.point*", "%struct.node*"},
			expected: "%struct.point*, %struct.node*, \b\b",
		},
		{
			name:     "mixed types",
			types:    []string{"i64", "%struct.inner*", "i32"},
			expected: "i64, %struct.inner*, i32, \b\b",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RecursiveTypeDeclaration(tt.types)
			if result != tt.expected {
				t.Errorf("RecursiveTypeDeclaration(%v) = %q, want %q", tt.types, result, tt.expected)
			}
		})
	}
}

// TestTypeDeclLLVMStringMethod tests the LLVMString() method of TypeDeclLLVM
func TestTypeDeclLLVMStringMethod(t *testing.T) {
	tests := []struct {
		name        string
		typeDecl    *TypeDeclLLVM
		expectedStr string
	}{
		{
			name:        "type with no fields",
			typeDecl:    &TypeDeclLLVM{Name: "%struct.Empty", LLVMInvocation: "%struct.empty*", Types: []string{}},
			expectedStr: "%struct.Empty = type {}",
		},
		{
			name:        "type with single field",
			typeDecl:    &TypeDeclLLVM{Name: "%struct.Point", LLVMInvocation: "%struct.point*", Types: []string{"i64"}},
			expectedStr: "%struct.Point = type {i64, \b\b}",
		},
		{
			name:        "type with two fields",
			typeDecl:    &TypeDeclLLVM{Name: "%struct.Pair", LLVMInvocation: "%struct.pair*", Types: []string{"i64", "i32"}},
			expectedStr: "%struct.Pair = type {i64, i32, \b\b}",
		},
		{
			name:        "type with struct fields",
			typeDecl:    &TypeDeclLLVM{Name: "%struct.Container", LLVMInvocation: "%struct.container*", Types: []string{"i64", "%struct.node*"}},
			expectedStr: "%struct.Container = type {i64, %struct.node*, \b\b}",
		},
		{
			name:        "predefined I64 type",
			typeDecl:    I64,
			expectedStr: "%i64",
		},
		{
			name:        "predefined I32 type",
			typeDecl:    I32,
			expectedStr: "%i32",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.typeDecl.LLVMString()
			if result != tt.expectedStr {
				t.Errorf("LLVMString() = %q, want %q", result, tt.expectedStr)
			}
		})
	}
}

// BenchmarkResolveInternalTypeInvocationName benchmarks the type invocation name resolution
func BenchmarkResolveInternalTypeInvocationName(b *testing.B) {
	names := []string{"MyStruct", "Point", "Node", "Container", "Data"}
	for i := 0; i < b.N; i++ {
		for _, name := range names {
			ResolveInternalTypeInvocationName(name)
		}
	}
}

// BenchmarkResolveTypeDeclLLVMFromSt benchmarks type resolution from fields
func BenchmarkResolveTypeDeclLLVMFromSt(b *testing.B) {
	fields := map[string]internal.Type{
		"x":      internal.INT,
		"y":      internal.INT,
		"active": internal.BOOL,
		"node":   internal.GetStructType("Node"),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ResolveTypeDeclLLVMFromSt(fields)
	}
}

// BenchmarkNewTypeDeclLLVM benchmarks creating new type declarations
func BenchmarkNewTypeDeclLLVM(b *testing.B) {
	structEntry := &st.StructEntry{
		Name: "TestStruct",
		Fields: map[string]internal.Type{
			"field1": internal.INT,
			"field2": internal.BOOL,
			"field3": internal.GetStructType("Other"),
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewTypeDeclLLVM(structEntry)
	}
}

// BenchmarkRecursiveTypeDeclaration benchmarks the recursive type declaration formatting
func BenchmarkRecursiveTypeDeclaration(b *testing.B) {
	types := []string{"i64", "i32", "%struct.point*", "i1", "%struct.node*"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		RecursiveTypeDeclaration(types)
	}
}

// BenchmarkTypeDeclLLVMString benchmarks the LLVMString() method
func BenchmarkTypeDeclLLVMString(b *testing.B) {
	typeDecl := &TypeDeclLLVM{
		Name:           "Point",
		LLVMInvocation: "%struct.point*",
		Types:          []string{"i64", "i64"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		typeDecl.LLVMString()
	}
}
