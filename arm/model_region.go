package arm

type Region struct {
	id     string
	instrs []Instruction
}

func NewRegion(id string) *Region {
	return &Region{id: id, instrs: []Instruction{}}
}
func (r *Region) AddInstr(instr Instruction) {
	r.instrs = append(r.instrs, instr)
}
