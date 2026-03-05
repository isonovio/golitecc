package arm

import "strings"

type Region struct {
	id         string
	recentCond string
	icmps      map[string]Cond
	instrs     []Instruction
}

func NewRegion(id string) *Region {
	return &Region{id: id, instrs: []Instruction{}, icmps: make(map[string]Cond)}
}
func (r *Region) AddInstr(instr Instruction) {
	r.instrs = append(r.instrs, instr)
}

func (r *Region) AddIcmpCondition(llvmRegister string, cond Cond) {
	r.icmps[llvmRegister] = cond
}

func (r *Region) GetIcmpCondition(llvmRegister string) Cond {
	llvmRegister = StripHeaderFromLlvmRegister(llvmRegister)
	if val, ok := r.icmps[llvmRegister]; ok {
		return val
	}
	panic("Icmp condition not found for llvm register " + llvmRegister)
}

func StripHeaderFromLlvmRegister(llvmRegister string) string {
	if strings.HasPrefix(llvmRegister, "%_") {
		llvmRegister = llvmRegister[2:]
	}
	if strings.HasPrefix(llvmRegister, "%") {
		llvmRegister = llvmRegister[1:]
	}
	return llvmRegister
}
