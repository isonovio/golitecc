package llvm

// import (
//     "golite/context"
//     "golite/internal"
//     "golite/st"
//     "testing"
// )

// func TestResolveInternalTypeInvocationName(t *testing.T) {
//     tests := []struct {
//         name     string
//         input    string
//         expected string
//     }{
//         {name: "lowercase", input: "foo", expected: "%struct.foo*"},
//         {name: "uppercase", input: "Foo", expected: "%struct.Foo*"},
//         {name: "mixed", input: "MyStruct", expected: "%struct.MyStruct*"},
//         {name: "empty", input: "", expected: "%struct.*"},
//     }

//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             if got := ResolveInternalTypeInvocationName(tt.input); got != tt.expected {
//                 t.Fatalf("ResolveInternalTypeInvocationName(%q) = %q, want %q", tt.input, got, tt.expected)
//             }
//         })
//     }
// }

// func TestBuiltInDeclLLVMStrings(t *testing.T) {
//     tests := []struct {
//         name     string
//         decl     *BuiltInDecl
//         expected string
//     }{
//         {name: "i64", decl: I64, expected: "i64"},
//         {name: "i32", decl: I32, expected: "i32"},
//         {name: "i16", decl: I16, expected: "i16"},
//         {name: "i8", decl: I8, expected: "i8"},
//         {name: "i1", decl: I1, expected: "i1"},
//     }

//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             if got := tt.decl.LLVMDeclaration(); got != tt.expected {
//                 t.Fatalf("LLVMDeclaration() = %q, want %q", got, tt.expected)
//             }
//             if got := tt.decl.LLVMInvocation(); got != tt.expected {
//                 t.Fatalf("LLVMInvocation() = %q, want %q", got, tt.expected)
//             }
//         })
//     }
// }

// func TestRecursiveTypeDeclaration(t *testing.T) {
//     tests := []struct {
//         name     string
//         types    []string
//         expected string
//     }{
//         {name: "empty", types: []string{}, expected: ""},
//         {name: "one", types: []string{"i64"}, expected: "i64, \b\b"},
//         {name: "two", types: []string{"i64", "i32"}, expected: "i64, i32, \b\b"},
//         {name: "struct", types: []string{"%struct.point*"}, expected: "%struct.point*, \b\b"},
//     }

//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             if got := RecursiveTypeDeclaration(tt.types); got != tt.expected {
//                 t.Fatalf("RecursiveTypeDeclaration(%v) = %q, want %q", tt.types, got, tt.expected)
//             }
//         })
//     }
// }

// func TestResolveTypeDeclLLVMFromSt(t *testing.T) {
//     structType := internal.GetStructPtrType("Node")
//     tests := []struct {
//         name     string
//         input    internal.Type
//         expected string
//     }{
//         {name: "int", input: internal.INT, expected: "i64"},
//         {name: "bool", input: internal.BOOL, expected: "i64"},
//         {name: "struct", input: structType, expected: "%struct.Node*"},
//     }

//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             if got := ResolveTypeDeclLLVMFromSt(tt.input); got != tt.expected {
//                 t.Fatalf("ResolveTypeDeclLLVMFromSt(%q) = %q, Got %q", tt.input.String(), got, tt.expected)
//             }
//         })
//     }
// }

// func TestResolveTypesDeclLLVMFromSt(t *testing.T) {
//     fields := map[string]internal.Type{
//         "x":    internal.INT,
//         "y":    internal.INT,
//         "flag": internal.BOOL,
//         "node": internal.GetStructPtrType("Node"),
//     }

//     got := ResolveTypesDeclLLVMFromSt(fields)
//     counts := map[string]int{}
//     for _, ty := range got {
//         counts[ty]++
//     }

//     expected := map[string]int{
//         "i64":           3,
//         "%struct.Node*": 1,
//     }

//     for ty, count := range expected {
//         if counts[ty] != count {
//             t.Fatalf("ResolveTypesDeclLLVMFromSt count for %q = %d, want %d", ty, counts[ty], count)
//         }
//     }
// }

// func TestStructDeclLLVMStrings(t *testing.T) {
//     structEntry := &st.StructEntry{
//         Name: "Point",
//         Fields: map[string]internal.Type{
//             "x": internal.INT,
//             "y": internal.INT,
//         },
//     }
//     decl := NewStructDecl(structEntry)

//     if decl.formattedName != "%struct.Point" {
//         t.Fatalf("formattedName = %q, want %q", decl.formattedName, "%struct.Point")
//     }

//     declaration := "%struct.Point = type {i64, i64, \b\b}"
//     if got := decl.LLVMDeclaration(); got != declaration {
//         t.Fatalf("LLVMDeclaration() = %q, want %q", got, declaration)
//     }

//     invocation := "%struct.Point*"
//     if got := decl.LLVMInvocation(); got != invocation {
//         t.Fatalf("LLVMInvocation() = %q, want %q", got, invocation)
//     }
// }

// func TestGlobalVariableLLVMStrings(t *testing.T) {
//     entry := &st.VarEntry{Name: "count", Ty: internal.INT}
//     global := NewGlobalVariable(entry, "0")

//     if got := global.LLVMInvocation(); got != "@count" {
//         t.Fatalf("LLVMInvocation() = %q, want %q", got, "@count")
//     }

//     if got := global.LLVMDeclaration(); got != "@count = common global i64 0" {
//         t.Fatalf("LLVMDeclaration() = %q, want %q", got, "@count = common global i64 0")
//     }
// }

// func TestLLVMAccessorSatisfaction(t *testing.T) {
//     var _ LLVMAccessor = I64
//     var _ LLVMAccessor = &StructDecl{}
//     var _ LLVMAccessor = &GlobalVariable{}
//     var _ LLVMAccessor = &FunctionDeclaration{}
// }

// func TestGlobalVariableConstructor(t *testing.T) {
//     tests := []struct {
//         name          string
//         varEntry      *st.VarEntry
//         initValue     string
//         expectedName  string
//         expectedDecl  string
//         expectedInvoc string
//     }{
//         {
//             name:          "int variable with zero",
//             varEntry:      &st.VarEntry{Name: "counter", Ty: internal.INT},
//             initValue:     "0",
//             expectedName:  "@counter",
//             expectedDecl:  "@counter = common global i64 0",
//             expectedInvoc: "@counter",
//         },
//         {
//             name:          "bool variable with zero",
//             varEntry:      &st.VarEntry{Name: "flag", Ty: internal.BOOL},
//             initValue:     "0",
//             expectedName:  "@flag",
//             expectedDecl:  "@flag = common global i64 0",
//             expectedInvoc: "@flag",
//         },
//         {
//             name:          "struct variable",
//             varEntry:      &st.VarEntry{Name: "node", Ty: internal.GetStructPtrType("Node")},
//             initValue:     "null",
//             expectedName:  "@node",
//             expectedDecl:  "@node = common global %struct.Node* null",
//             expectedInvoc: "@node",
//         },
//     }

//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             gv := NewGlobalVariable(tt.varEntry, tt.initValue)
//             if gv.formattedName != tt.expectedName {
//                 t.Errorf("formattedName = %q, want %q", gv.formattedName, tt.expectedName)
//             }
//             if got := gv.LLVMDeclaration(); got != tt.expectedDecl {
//                 t.Errorf("LLVMDeclaration() = %q, want %q", got, tt.expectedDecl)
//             }
//             if got := gv.LLVMInvocation(); got != tt.expectedInvoc {
//                 t.Errorf("LLVMInvocation() = %q, want %q", got, tt.expectedInvoc)
//             }
//         })
//     }
// }

// func TestStructDeclConstructor(t *testing.T) {
//     tests := []struct {
//         name         string
//         structEntry  *st.StructEntry
//         expectedName string
//         minTypes     int
//     }{
//         {
//             name: "simple struct",
//             structEntry: &st.StructEntry{
//                 Name: "Point",
//                 Fields: map[string]internal.Type{
//                     "x": internal.INT,
//                     "y": internal.INT,
//                 },
//             },
//             expectedName: "%struct.Point",
//             minTypes:     2,
//         },
//         {
//             name: "empty struct",
//             structEntry: &st.StructEntry{
//                 Name:   "Empty",
//                 Fields: map[string]internal.Type{},
//             },
//             expectedName: "%struct.Empty",
//             minTypes:     0,
//         },
//         {
//             name: "nested struct",
//             structEntry: &st.StructEntry{
//                 Name: "Container",
//                 Fields: map[string]internal.Type{
//                     "data": internal.GetStructPtrType("Node"),
//                     "id":   internal.INT,
//                 },
//             },
//             expectedName: "%struct.Container",
//             minTypes:     2,
//         },
//     }

//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             sd := NewStructDecl(tt.structEntry)
//             if sd.formattedName != tt.expectedName {
//                 t.Errorf("formattedName = %q, want %q", sd.formattedName, tt.expectedName)
//             }
//             if len(sd.Types) < tt.minTypes {
//                 t.Errorf("Types length = %d, want at least %d", len(sd.Types), tt.minTypes)
//             }
//             if sd.StructEntry != tt.structEntry {
//                 t.Errorf("StructEntry not stored correctly")
//             }
//         })
//     }
// }

// func TestNewControlFlowGraph(t *testing.T) {
//     cfg := NewProgram(make([]*context.CompilerError, 0), "test.ll", "x86_64-unknown-linux-gnu")

//     if cfg.SourceFilename != "test.ll" {
//         t.Errorf("SourceFilename = %q, want %q", cfg.SourceFilename, "test.ll")
//     }
//     if cfg.TargetTriplet != "x86_64-unknown-linux-gnu" {
//         t.Errorf("TargetTriplet = %q, want %q", cfg.TargetTriplet, "x86_64-unknown-linux-gnu")
//     }
//     if cfg.TypeDeclarations == nil {
//         t.Error("TypeDeclarations should not be nil")
//     }
//     if cfg.VariableDeclarations == nil {
//         t.Error("VariableDeclarations should not be nil")
//     }
//     if cfg.FunctionDeclarations == nil {
//         t.Error("FunctionDeclarations should not be nil")
//     }
//     if len(cfg.TypeDeclarations) != 0 {
//         t.Errorf("TypeDeclarations should be empty, got %d", len(cfg.TypeDeclarations))
//     }
// }

// func TestControlFlowGraphString(t *testing.T) {
//     cfg := NewProgram(make([]*context.CompilerError, 0), "source \"test.ll\"", "target triple = \"x86_64-pc-linux-gnu\"")

//     // Add a type declaration
//     structEntry := &st.StructEntry{
//         Name: "Point",
//         Fields: map[string]internal.Type{
//             "x": internal.INT,
//             "y": internal.INT,
//         },
//     }
//     cfg.TypeDeclarations["Point"] = NewStructDecl(structEntry)

//     // Add a variable declaration
//     cfg.VariableDeclarations["counter"] = NewGlobalVariable(&st.VarEntry{Name: "counter", Ty: internal.INT}, "0")

//     result := cfg.String()

//     // Check for header
//     if !contains(result, "// Code generated by llvm; DO NOT EDIT.") {
//         t.Error("Missing header comment")
//     }
//     if !contains(result, "source \"test.ll\"") {
//         t.Error("Missing source filename")
//     }
//     if !contains(result, "target triple = \"x86_64-pc-linux-gnu\"") {
//         t.Error("Missing target triplet")
//     }
//     if !contains(result, "%struct.Point = type") {
//         t.Error("Missing type declaration")
//     }
//     if !contains(result, "@counter = common global i64 0") {
//         t.Error("Missing variable declaration")
//     }
// }

// func TestBuiltInDeclTypes(t *testing.T) {
//     builtins := []*BuiltInDecl{I64, I32, I16, I8, I1}
//     expectedNames := []string{"i64", "i32", "i16", "i8", "i1"}

//     for i, builtin := range builtins {
//         if builtin.llvmName != expectedNames[i] {
//             t.Errorf("Builtin %d: llvmName = %q, want %q", i, builtin.llvmName, expectedNames[i])
//         }
//     }
// }

// func TestResolveTypeDeclLLVMFromStEdgeCases(t *testing.T) {
//     tests := []struct {
//         name     string
//         input    internal.Type
//         expected string
//     }{
//         {
//             name:     "pointer to struct with asterisk",
//             input:    internal.GetStructPtrType("Node"),
//             expected: "%struct.Node*",
//         },
//         {
//             name:     "int type",
//             input:    internal.INT,
//             expected: "i64",
//         },
//         {
//             name:     "bool type",
//             input:    internal.BOOL,
//             expected: "i64",
//         },
//     }

//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             result := ResolveTypeDeclLLVMFromSt(tt.input)
//             if result != tt.expected {
//                 t.Errorf("ResolveTypeDeclLLVMFromSt(%v) = %q, want %q", tt.input, result, tt.expected)
//             }
//         })
//     }
// }

// func TestRecursiveTypeDeclarationEdgeCases(t *testing.T) {
//     tests := []struct {
//         name     string
//         types    []string
//         expected string
//     }{
//         {
//             name:     "empty slice",
//             types:    []string{},
//             expected: "",
//         },
//         {
//             name:     "single element",
//             types:    []string{"i64"},
//             expected: "i64, \b\b",
//         },
//         {
//             name:     "multiple primitives",
//             types:    []string{"i64", "i32", "i1"},
//             expected: "i64, i32, i1, \b\b",
//         },
//         {
//             name:     "mixed with pointers",
//             types:    []string{"i64", "%struct.Node*", "i32"},
//             expected: "i64, %struct.Node*, i32, \b\b",
//         },
//     }

//     for _, tt := range tests {
//         t.Run(tt.name, func(t *testing.T) {
//             result := RecursiveTypeDeclaration(tt.types)
//             if result != tt.expected {
//                 t.Errorf("RecursiveTypeDeclaration(%v) = %q, want %q", tt.types, result, tt.expected)
//             }
//         })
//     }
// }

// func TestGlobalVariableFields(t *testing.T) {
//     entry := &st.VarEntry{Name: "test", Ty: internal.INT}
//     gv := NewGlobalVariable(entry, "42")

//     if gv.variableEntry != entry {
//         t.Error("variableEntry not stored correctly")
//     }
//     if gv.formattedName != "@test" {
//         t.Errorf("formattedName = %q, want @test", gv.formattedName)
//     }
//     if gv.ty != "i64" {
//         t.Errorf("ty = %q, want i64", gv.ty)
//     }
//     if gv.value != "42" {
//         t.Errorf("value = %q, want 42", gv.value)
//     }
// }

// func TestStructDeclFields(t *testing.T) {
//     entry := &st.StructEntry{
//         Name: "Test",
//         Fields: map[string]internal.Type{
//             "x": internal.INT,
//         },
//     }
//     sd := NewStructDecl(entry)

//     if sd.StructEntry != entry {
//         t.Error("StructEntry not stored correctly")
//     }
//     if sd.formattedName != "%struct.Test" {
//         t.Errorf("formattedName = %q, want %%struct.Test", sd.formattedName)
//     }
//     if len(sd.Types) != 1 {
//         t.Errorf("Types length = %d, want 1", len(sd.Types))
//     }
// }

// // Helper function for string containment checks
// func contains(s, substr string) bool {
//     return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
//         (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
//             func() bool {
//                 for i := 0; i <= len(s)-len(substr); i++ {
//                     if s[i:i+len(substr)] == substr {
//                         return true
//                     }
//                 }
//                 return false
//             }()))
// }

// // Benchmark tests
// func BenchmarkResolveInternalTypeInvocationName(b *testing.B) {
//     for i := 0; i < b.N; i++ {
//         ResolveInternalTypeInvocationName("MyStruct")
//     }
// }

// func BenchmarkRecursiveTypeDeclaration(b *testing.B) {
//     types := []string{"i64", "i32", "%struct.Node*", "i1"}
//     b.ResetTimer()
//     for i := 0; i < b.N; i++ {
//         RecursiveTypeDeclaration(types)
//     }
// }

// func BenchmarkResolveTypeDeclLLVMFromSt(b *testing.B) {
//     typ := internal.INT
//     b.ResetTimer()
//     for i := 0; i < b.N; i++ {
//         ResolveTypeDeclLLVMFromSt(typ)
//     }
// }

// func BenchmarkNewGlobalVariable(b *testing.B) {
//     entry := &st.VarEntry{Name: "test", Ty: internal.INT}
//     b.ResetTimer()
//     for i := 0; i < b.N; i++ {
//         NewGlobalVariable(entry, "0")
//     }
// }

// func BenchmarkNewStructDecl(b *testing.B) {
//     entry := &st.StructEntry{
//         Name: "Point",
//         Fields: map[string]internal.Type{
//             "x": internal.INT,
//             "y": internal.INT,
//         },
//     }
//     b.ResetTimer()
//     for i := 0; i < b.N; i++ {
//         NewStructDecl(entry)
//     }
// }
