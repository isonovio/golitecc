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
