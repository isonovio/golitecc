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

// if there is no previous instruction, return nil, false
// otherwise, return previous instruction and true
func (r *Region) PrevInstr() (Instruction, bool) {
	for i := len(r.instrs) - 1; i >= 0; i-- {
		instr := r.instrs[i]
		switch instr.(type) {
		case *CommentInstr:
			continue
		default:
			return instr, true
		}
	}
	return nil, false
}
