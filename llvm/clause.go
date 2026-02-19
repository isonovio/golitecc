package llvm

type Clause interface {
	ToLLVM() string
}
