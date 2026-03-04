package arm

import (
	"fmt"
	"strings"
)

type Function struct {
	id      string
	regions []*Region
}

func NewFunction(id string) *Function {
	return &Function{id: id, regions: []*Region{}}
}
func (fn *Function) AddRegion(id string) *Region {
	r := NewRegion(id)
	fn.regions = append(fn.regions, r)
	return r
}
func (fn *Function) ToArm() string {
	sb := strings.Builder{}

	fmt.Fprintf(&sb, "        .type %s, %%function\n", fn.id)
	fmt.Fprintf(&sb, "        .global %s\n", fn.id)
	fmt.Fprintf(&sb, "        .p2align 2\n")

	fmt.Fprintf(&sb, "%s:\n", fn.id)
	for _, r := range fn.regions {
		fmt.Fprintf(&sb, "    .%s:\n", r.id)
		for _, instr := range r.instrs {
			fmt.Fprintf(&sb, "        %s\n", instr.ToArm())
		}
	}

	fmt.Fprintf(&sb, "\t.size %s, (. - %s)\n", fn.id, fn.id)

	return sb.String()
}
