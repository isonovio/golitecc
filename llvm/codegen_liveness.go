package llvm

import "golite/arm"

func (fn *OOSFunc) ComputeLiveness() {}

type OOSRegister struct {
	name        string
	start       int // -1 for at function start
	end         int
	physical    arm.Register
	spillOffset int // 0-indexing, -1 for not spilling
}
