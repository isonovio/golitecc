package llvm

type Block interface {
	String() string
	Parents() []Block
	Children() []Block
}

type BasicBlock struct {
}

func NewBasicBlock() *BasicBlock {
	return &BasicBlock{}
}

func (b *BasicBlock) String() string {
	return "; Fill in with AST"
}
func (b *BasicBlock) Parents() []Block {
	return nil
}
func (b *BasicBlock) Children() []Block {
	return nil
}
