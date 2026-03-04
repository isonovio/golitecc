package liveness

import (
	"fmt"
	"golite/arm"
)

type Register struct {
	name        string
	start       int
	end         int
	physical    arm.Register
	spillOffset int // 0-indexing, -1 for not spilling
}

func (r *Register) ToArm() string {
	return fmt.Sprintf("%s", r.physical)
}

func NewRegister(name string, start int, end int, physical arm.Register) *Register {
	return &Register{
		name:        name,
		start:       start,
		end:         end,
		physical:    physical,
		spillOffset: end,
	}
}

func NewRegisterWithSpill(name string, start int, end int, physical arm.Register, spill int) *Register {
	return &Register{
		name:        name,
		start:       start,
		end:         end,
		physical:    physical,
		spillOffset: spill,
	}
}

func (r *Register) String() string {
	return fmt.Sprintf("*liveness.Register{name: \"%s\", start/end: (%d, %d), physical: \"%s\"}",
		r.name, r.start, r.end, r.physical)
}
func (r *Register) Name() string {
	return r.name
}
func (r *Register) Start() int {
	return r.start
}
func (r *Register) End() int {
	return r.end
}
func (r *Register) Physical() arm.Register {
	return r.physical
}
