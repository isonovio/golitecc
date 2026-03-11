# David vs. GoLite-ith
And if you need the joke explained, I guess it wasn't that funny after all.

[![Go](https://github.com/mpcs51300-win26/proj-davidvsgoliteith/actions/workflows/go.yml/badge.svg)](https://github.com/mpcs51300-win26/proj-davidvsgoliteith/actions/workflows/go.yml)

# Table of Contents

- [Compiler](#compiler)
    - [Prerequisites](#prerequisites)
    - [Building](#building)
    - [Running](#running)
- [Benchmarking](#benchmarking)
    - [Examples](#examples)
    - [Optimizations](#optimizations)
    - [Correctness](#correctness)
- [GoLite](#golite)
    - [Specs](#specs)
- [Acknowledgements](#acknowledgements)

# Grading
- We used our first late day for Milestone 2.
- We used our second late day for Milestone 3.

# Compiler

## Prerequisites
1) GoLang >= 1.21.7
2) Java JRE >= 1.8
3) Support for ARM64
4) LLVM >= 14.0.0

## Building

### Use the Bash script
```bash
source build.sh
```
This build script:
1. Generates the lexer and parser according to the specifications in `grammars/`
2. Compiles the compiler into a binary named `golitecc`

### Use the Makefile
```shell
make clean generate build
```

## Running
Usage: `golitecc [-l] [-ast] [-names] [-llvm-ir=stack|reg] [-target=<target-triple>] [-O1] <input-file>`
- debug:
    - `-l`: Print the token stream
    - `-ast`: Print the AST
    - `-names`: Print the symbol table
- optimization:
    - `-O1`: Turn on optimizations
- target format: 
    - `-llvm-ir=stack`: Compile to stack-based LLVM IR code
    - `-llvm-ir=reg`: Compile to SSA-register-based LLVM IR code
    - deafult: Compile to ARM64 assembly code
- target architecture
    - `-target=<target-triple>`: Specify the target triple, which defaults to `x86_64-linux-gnu`


# Benchmarking

## Examples
- `benchmarks/` links to the benchmarks repository using Git Submodules.
- `test/bad/` contains syntactically and semantically incorrect Golite programs.
- `test/good/` contains correct Golite programs that are used to test various compiler features beyond correctness.

## Optimizations
### Constant Folding
Our compiler implements constant folding, which can be tested with `test/good/optimizer/const.golite`.
Specifically, the function
```golite
func fn1() bool {
    var a, b int;
    var x, y bool;

    a = 1 * 2;
    b = a + 1;
    x = a < b;
    y = a == b;

    return x && y;
}
```
Compiles to the following register-based LLVM IR code.
```llvm
define i1 @fn1() {
  L0:
    ret i1 0
}
```


## Correctness
This project provides testing on all [benchmark](https://github.com/mpcs51300-win26/golite-benchmarks) examples.
1. Pull the submodule linked to the `benchmarks` directory with `git submodule update --init --recursive`
2. Run `make test target=<target-triple>` (must specify, e.g., `x86_64-linux-gnu` or `arm64-apple-darwin22.2.9`). The recipe uses `diff` to test that the compiler LLVM IR code generates the expected result.

Our program passes all the given examples.
`diff` may show that some results are different, but it's due to the formatting issues of the source `output` file such as trailing newlines, not our program.

# Golite

## Specs
- [Class Site](https://lsamuels.github.io/mpcs51300-site/assignments/proj_overview/index.html) 

# Acknowledgements
* [A time-saving Makefile for your Go projects](https://www.alexedwards.net/blog/a-time-saving-makefile-for-your-go-projects) - Alex Edwards
