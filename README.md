# David vs. GoLite-ith
And if you need the joke explained, I guess it wasn't that funny after all.

[![Go](https://github.com/mpcs51300-win26/proj-davidvsgoliteith/actions/workflows/go.yml/badge.svg)](https://github.com/mpcs51300-win26/proj-davidvsgoliteith/actions/workflows/go.yml)



# Table of Contents

- [Instructions](#instructions)
  - [Prerequisites](#prerequisites)
  - [Building](#building)
  - [Running](#running)
  - [Alternative - Makefile](#alternative---makefile)
  - [Benchmarking Examples](#benchmarking-examples)
  - [Testing](#testing)
    - [Errors](#errors)
    - [Correctness](#correctness)
- [GoLite](#golite)
  - [Specs](#specs)
- [Acknowledgements](#acknowledgements)
- [Design](#design)
  - [AST](#ast)
  - [LLVM](#llvm)
    - [LLVMAccessor - Base Object](#llvmaccessor---base-object)
    - [program.go](#programgo)
    - [instruction.go](#instructiongo)
    - [graph.go](#graphgo)

# Instructions

## Prerequisites
1) GoLang >= 1.21.7
2) Java JRE >= 1.8
3) Support for ARM64

## Building
```bash
source build.sh
```
This build script:
1. Generates the lexer and parser according to the specifications in `grammars/`
2. Compiles the compiler into a binary named `golitecc`

## Running
Usage: `[-l] [-ast] [-names] [-llvm-stack|-S] [-target=<target-triple>] <input-file>`
- compiler:
    - `-l`: Print the token stream
    - `-ast`: Print the AST
    - `-names`: Print the symbol table
- compilation target: 
    - default: Compile to SSA-register-based LLVM IR code
    - `-llvm-stack`: Compile to stack-based LLVM IR code
    - `-S`: Compile to ARM64 assembly code
- architecture
    - `-target=<target-triple>`: Specify the target triple, which defaults to `x86_64-linux-gnu`

## Alternative - Makefile

An alternative way to build is as follows.
```shell
make clean generate build
```

## Benchmarking Examples
The `benchmarks` directory contains a set of grammatical and ungrammatical Golite programs to test the compiler's correctness.
Specifically, `benchmarks/good/all.golite` uses almost all features of the language.

## Testing
### Errors
The `test/bad` directory contains a set of examples with various syntactic and semantic errors.
Our compiler program catches all of them.

### Correctness
This project provides testing on all [benchmark](https://github.com/mpcs51300-win26/golite-benchmarks) examples.
1. Pull the submodule linked to the `benchmarks` directory with `git submodule update --init --recursive`
2. Run `make test target=<target-triple>` (must specify, e.g., `x86_64-linux-gnu` or `arm64-apple-darwin22.2.9`). The recipe uses `diff` to test that the compiler LLVM IR code generates the expected result.

Our program passes all the given examples.
`diff` may show that some results are different, but it's due to the formatting issues of the source `output` file such as trailing newlines, not our program.

# GoLite
## Specs
- [Class Site](https://lsamuels.github.io/mpcs51300-site/assignments/proj_overview/index.html) 

# Acknowledgements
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

## Arm Testing
### Qemu

### Setup