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

# Tooling

## Makefile
A complete list of commands can be found runnig `make help`

## antlr-install
If you need the antlr .jar file, `make antlr-install version=X.X.X` will install it to the grammar folder

## compile-arm
Generates the make arm assembly, `make compile-arm`

## qemu
If you have a compliant qemu vm (alpine linux w/ all pre-requs), this will clone the code locally and test on an arm64 vm.

# Benchmarking

## Examples
- `benchmarks/` links to the benchmarks repository using Git Submodules.
- `test/bad/` contains syntactically and semantically incorrect Golite programs.
- `test/good/` contains correct Golite programs that are used to test various compiler features beyond correctness.

## Test Scripts
- `make arm-comp` - Check benchmarks for compilation
- `make arm-sync` - Push the compilations to the wing server
- `make arm-test` - Execute the compiled .s files on the wing server (aarm64)
- `make test/custom` - Run all custom tests
- `make test/cover` - Calculate the coverage of our tests
- `make test/bench/cover` - Benchmark the code

## Correctness
This project provides testing on all [benchmark](https://github.com/mpcs51300-win26/golite-benchmarks) examples.
1. Pull the submodule linked to the `benchmarks` directory with `git submodule update --init --recursive`
2. Run `make test target=<target-triple>` (must specify, e.g., `x86_64-linux-gnu` or `arm64-apple-darwin22.2.9`). The recipe uses `diff` to test that the compiler LLVM IR code generates the expected result.

Our program passes all the given examples.
`diff` may show that some results are different, but it's due to the formatting issues of the source `output` file such as trailing newlines, not our program.


# Optimizations
## Constant Folding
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

## Static String Reduction
When adding static strings to the module, we use this to optimize the number of duplicate stings added to the generated arm.  If its detected to be a duplicate, we write a lookup in a seprate table, so when we go emit the final set of instructions, we can use the lookup table to resolve to the first occurance discovered of the duplicate.

Consider this example,
```go
func main() {
    ...
    printf("%d\n", sum(v));
    ...
    printf("%d\n", a);
    for (a > 24 || a < 16) {
        ...
        printf("%d\n", a);
    }
}
```

The original arm would have generated something like the following

```arm
// Static Strings:
._str_3:
        .asciz "%ld\n"
        .size "._str_3", 5


._str_2:
        .asciz "%ld\n"
        .size "._str_2", 5
        
._str_1:
        .asciz "%ld\n"
        .size "._str_1", 5

._str_0:
        .asciz "%ld"
        .size "._str_0", 4
```

The reduction will look like this
```arm
// Static Strings:
._str_1:
        .asciz "%ld\n"
        .size "._str_1", 5

._str_0:
        .asciz "%ld"
        .size "._str_0", 4
```




# Golite

## Specs
- [Class Site](https://lsamuels.github.io/mpcs51300-site/assignments/proj_overview/index.html) 

# Acknowledgements
* [A time-saving Makefile for your Go projects](https://www.alexedwards.net/blog/a-time-saving-makefile-for-your-go-projects) - Alex Edwards
