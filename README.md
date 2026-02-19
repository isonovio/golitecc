# David vs. GoLite-ith
And if you need the joke explained, I guess it wasn't that funny after all.

[![Go](https://github.com/mpcs51300-win26/proj-davidvsgoliteith/actions/workflows/go.yml/badge.svg)](https://github.com/mpcs51300-win26/proj-davidvsgoliteith/actions/workflows/go.yml)
# Automatic Testing
Every `main` branch is tested against our unit tests automatically with GithubActions.  You can inspect that here
[Go.yml](./.github/workflows/go.yml)

# Instructions

## Prerequisites
1) GoLang >= 1.22
2) Java JRE >= 1.8

## Building
```bash
source build.sh
```
This build script:
1. Generates the lexer and parser according to the specifications in `grammars/`
2. Compiles the compiler into a binary named `golitecc`

## Running
Usage: `golitecc [-l] [-p] <input-source-file>`
- `-l`: Print the token stream
- `-p`: Print the AST

## Benchmarking Examples
The `benchmarks` directory contains a set of grammatical and ungrammatical Golite programs to test the compiler's correctness.
Specifically, `benchmarks/good/all.golite` uses almost all features of the language.

# Golite
## Specs
- [Class Site](https://lsamuels.github.io/mpcs51300-site/assignments/proj_overview/index.html) 

# Acknoledgements
* [A time-saving Makefile for your Go projects](https://www.alexedwards.net/blog/a-time-saving-makefile-for-your-go-projects) - Alex Edwards

# Design
## AST
- Program = []TypeDecl + []VarDecl + []FuncDecl
    - TypeDecl = ID + []FieldDecl
    - VarDecl = ID + Type
    - FuncDecl = ID + []FieldDecl + Type? + []VarDecl + []Statement
- Statement = AssignStmt | PrintStmt | ReadStmt | DeleteStmt | CondStmt | LoopStmt | ReturnStmt | InvocStmt
    - AssignStmt = LValue + Expression
    - PrintStmt = String + []Expression
    - ReadStmt = LValue
    - DeleteStmt = Expression
    - CondStmt = Expression + []Statement + []Statement?
    - LoopStmt = Expression + []Statement
    - ReturnStmt = Expression
    - InvocStmt = InvocExpr
- Expression = InvocExpr | FieldExpr | NewptrExpr | VarExpr | BinaryExpr | UnaryExpr | Literal
    - InvocExpr = ID + []Expression; `func_name(arg1, ...)`
    - FieldExpr = Expression + ID; `expr.field_name`
    - NewptrExpr = ID; `new type_name`
    - VarExpr = ID; `x`
    - BinaryExpr = BinOp + Expression + Expression
    - UnaryExpr = UnOp + Expression
    - Literal = IntLit | BoolLit | NilLit
- LValue = FieldExpr | VarExpr
- Type = INT | BOOL | *Struct
- FieldDecl = ID + Type

## LLVM
LLVM Package: llvm

### LLVMAccessor - Base Object
Every llvm object (Memory, Register, Literal, ...) is a LLVMAccessor.  This interface has two functions, `LLVMDeclaration()` and `LLVMInvocation()`.
As implied, Decleration is called when the llvm object is declared.  The most used one is Invocation, which returns the string 
that would 'invoke' it.  For a register its `%__r10`, for a global its `@globalInt`, for a function its `@main`, for an I64 its `i64`.
You do not need to think about the invocation for any object.  So long as it's the correct type, it will resolve correctly.

A sub interface is Memory.  This comprises Registers and Literals.  It's just a simple way to link register and type.  Same for literal.
The only annoyance is a type is also a LLVMAccessor, so don't confuse the two.

```go
type LLVMAccessor interface {
    LLVMDeclaration() string //What you call to write type
    LLVMInvocation() string  //What you call to write type
}
```

### program.go

The Program struct is the record of truth when building the LLVM.  It issues registers, lables, and string_names via
`NextAvailableRegister()`, `NextAvailableLabel()`, `NextAvailableConstantString()`.  Execute the translation with `Exec(program *ast.Program)`,
and get the .ll string with `String()`.

### instruction.go
I.G. all instruction literals (formats, stings, etc...) are located in this file.  All instructions implement `isInstruction()` and `String()`.
The majority have `New*` functions, but not all.  Again, In General, they will take a targetMemory, sourceMemory, and other vars as needed.

The other location for formats, strings, literals, is `container.go`.  It has a few literals due to legacy code and it just worked.
Sometimes it was because the specific pattern was a one off, and it just made sense to keep it there.

### graph.go
This is the brain.  It does the recursive linking and instruction creation.  At this point, most of the errors are container here.

```go
type Program struct {
    //Source Filename
    SourceFilename string
    //Target ASM
    TargetTriplet  string

    //Converted from AST
    TypeDeclarations     map[string]*StructDecl
    //Converted from AST
    VariableDeclarations map[string]*GlobalVariable
    //Converted from AST
    FunctionDeclarations map[string]*FunctionDeclaration
    //Generated as Blocks are created.  Each Label -> Block
    LabelDeclarations    map[string]*LabelDeclaration
    //Specific C Function Calls
    CFuncDeclarations    map[string]*FunctionDeclaration
    //Constant strings for printf
    ConstantStrings      map[string]*StringConstantDeclaration

    //Constant reference to the symboltable
    symbolTable st.SymbolTable

    //The last allocated register   %__r%d
    lastUsedRegister       int
    //The last issued Label         L%d
    lastUsedLabel          int
    //The last issued String Name   @.format%d
    lastUsedConstantString int

    errors []*context.CompilerError
}
```
