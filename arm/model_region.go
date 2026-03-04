package arm

type Region struct {
	id         string
	recentCond string
	instrs     []Instruction
}

func NewRegion(id string) *Region {
	return &Region{id: id, instrs: []Instruction{}}
}
func (r *Region) AddInstr(instr Instruction) {
	r.instrs = append(r.instrs, instr)
}

func (r *Region) SetMostRecentIcmp(op string) {
	r.recentCond = op
}

func (r *Region) GetMostRecentIcmp() string {
	return r.recentCond
}
