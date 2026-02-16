package llvm

type Block interface {
	String() string
	Parents() []Block
	Children() []Block
}
