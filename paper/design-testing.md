# Testing and Tooling

## Testing
We have included a set of custom tests in `./test/`  They can be executed through the `golitecc` executable.
You can also run through the benchmarks
* `make arm-comp` - Check benchmarks for compilation
* `make arm-sync` - Push the compilations to the wing server
* `make arm-test` - Execute the compiled .s files on the wing server (aarm64)
* `make test/custom` - Run all custom tests
* `make test/cover` - Calculate the coverage of our tests
* `make test/bench/cover` - Benchmark the code

## Tooling
Of course there is the `build.sh` file, which will generate and build the `golitecc` executable.

### Golitecc
```bash
golitecc [-l] [-ast] [-names] [-llvm-ir=stack|reg] [-target=<target-triple>] [-O1] <input-file>
```

### Makefile
There is also the makefile

The simplest option is to use `make tidy generate build`.  This will do all the pre-requisites for compiling.
A complete list of commands can be found runnig `make help`

#### antlr-install
If you need the antlr .jar file, `make antlr-install version=X.X.X` will install it to the grammar folder

#### compile-arm
Generates the make arm assembly, `make compile-arm`

#### qemu
If you have a compliant qemu vm (alpine linux w/ all pre-requs), this will clone the code locally and test on an arm64 vm.