package llvm

import "golite/arm"

func (fn *InternFunc) ComputeLiveness() {}

type Register struct {
	name        string
	start       int
	end         int
	physical    arm.Register
	spillOffset int // 0-indexing, -1 for not spilling
}
