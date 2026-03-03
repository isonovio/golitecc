package arm

import "fmt"

// BranchCondition
// The various comparisons to be made when branching.
type BranchCondition string

const (
	EQ = "EQ"
	NE = "NE"
	CS = "CS"
	CC = "CC"
	MI = "MI"
	PL = "PL"
	VS = "VS"
	VC = "VC"
	HI = "HI"
	LS = "LS"
	GE = "GE"
	LT = "LT"
	GT = "GT"
	AL = "AL"
	NV = "NV"
)

// BranchDirectLabelInstruction
// Instructs the PC to branch NOW to the label.
// @note - Can be an address.  Please do not do this - (Mark)
type BranchDirectLabelInstruction struct {
	destination *string
}

func (i *BranchDirectLabelInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewBranchDirectLabelInstruction(label string) *BranchDirectLabelInstruction {
	return NewBranchDirectLabelInstructionDetailed(label)
}
func NewBranchDirectLabelInstructionDetailed(label string) *BranchDirectLabelInstruction {
	return &BranchDirectLabelInstruction{
		destination: &label,
	}
}
func (i *BranchDirectLabelInstruction) ToArm() string {
	return fmt.Sprintf("BR %s;\t\t br label %s", i.destination, i.destination)
}

// ConditionalBranchDirectLabelInstruction
// Instructs the PC to branch NOW to the label based on the condition provided.
type ConditionalBranchDirectLabelInstruction struct {
	destination *string

	condition BranchCondition
}

func (i *ConditionalBranchDirectLabelInstruction) String() string {
	//TODO implement me
	panic("implement me")
}

func NewConditionalBranchDirectLabelInstruction(destination string, condition BranchCondition) *ConditionalBranchDirectLabelInstruction {
	return NewConditionalBranchDirectLabelInstructionDetailed(destination, condition)
}
func NewConditionalBranchDirectLabelInstructionDetailed(destination string, condition BranchCondition) *ConditionalBranchDirectLabelInstruction {
	return &ConditionalBranchDirectLabelInstruction{
		destination: &destination,
		condition:   condition,
	}
}
func (i *ConditionalBranchDirectLabelInstruction) ToArm() string {
	return fmt.Sprintf("BR.%s %s;", i.condition, i.destination)
}
