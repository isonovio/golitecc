package arm

// // BranchCondition
// // The various comparisons to be made when branching.
// type BranchCondition string

// const (
// 	EQ = "EQ"
// 	NE = "NE"
// 	CS = "CS"
// 	CC = "CC"
// 	MI = "MI"
// 	PL = "PL"
// 	VS = "VS"
// 	VC = "VC"
// 	HI = "HI"
// 	LS = "LS"
// 	GE = "GE"
// 	LT = "LT"
// 	GT = "GT"
// 	AL = "AL"
// 	NV = "NV"
// )

// func ConvertToBranchCondition(op string) BranchCondition {
// 	return EQ
// }

// // BranchDirectLabelInstruction
// // Instructs the PC to branch NOW to the label.
// // @note - Can be an address.  Please do not do this - (Mark)
// type BranchDirectLabelInstruction struct {
// 	destination *string
// 	comment     any
// }

// func (i *BranchDirectLabelInstruction) String() string {
// 	//TODO implement me
// 	panic("implement me")
// }

// func NewBranchDirectLabelInstruction(label string) *BranchDirectLabelInstruction {
// 	return NewBranchDirectLabelInstructionDetailed(label, "")
// }
// func NewBranchDirectLabelInstructionDetailed(label string, comment string) *BranchDirectLabelInstruction {
// 	return &BranchDirectLabelInstruction{
// 		destination: &label,
// 		comment:     comment,
// 	}
// }
// func (i *BranchDirectLabelInstruction) ToArm() string {
// 	return fmt.Sprintf("BR %s\t\t\t@ %s", i.destination, i.comment)
// }

// // ConditionalBranchDirectLabelInstruction
// // Instructs the PC to branch NOW to the label based on the condition provided.
// type ConditionalBranchDirectLabelInstruction struct {
// 	destination *string

// 	condition BranchCondition
// }

// func (i *ConditionalBranchDirectLabelInstruction) String() string {
// 	//TODO implement me
// 	panic("implement me")
// }

// func NewConditionalBranchDirectLabelInstruction(destination string, condition BranchCondition) *ConditionalBranchDirectLabelInstruction {
// 	return NewConditionalBranchDirectLabelInstructionDetailed(destination, condition)
// }
// func NewConditionalBranchDirectLabelInstructionDetailed(destination string, condition BranchCondition) *ConditionalBranchDirectLabelInstruction {
// 	return &ConditionalBranchDirectLabelInstruction{
// 		destination: &destination,
// 		condition:   condition,
// 	}
// }
// func (i *ConditionalBranchDirectLabelInstruction) ToArm() string {
// 	return fmt.Sprintf("BR.%s %s", i.condition, i.destination)
// }

// type CommentInstruction struct {
// 	comment       *string
// 	commentLength int
// }

// func NewCommentInstruction(comment string) *CommentInstruction {
// 	return &CommentInstruction{comment: &comment, commentLength: 80}
// }
// func (i *CommentInstruction) String() string {
// 	return "Comment(" + *i.comment + ")"
// }
// func (i *CommentInstruction) ToArm() string {
// 	sb := new(strings.Builder)
// 	currentOffset := 0
// 	nextOffset := i.commentLength
// 	earlyTerm := false
// 	for !earlyTerm && currentOffset < len(*i.comment) {
// 		if nextOffset > len(*i.comment) || nextOffset <= (len(*i.comment)*100)/5 {
// 			nextOffset = len(*i.comment)
// 			earlyTerm = true
// 		}
// 		sb.WriteString("@ " + (*i.comment)[currentOffset:nextOffset] + "\n\t")
// 		currentOffset += i.commentLength
// 		nextOffset += i.commentLength
// 	}

// 	return sb.String()[:len(sb.String())-2]
// }

// type ReturnInstruction struct {
// 	ret Register
// }

// func NewReturnInstruction(ret Register) *ReturnInstruction {
// 	return &ReturnInstruction{ret: ret}
// }
// func NewDefaultReturnInstruction() *ReturnInstruction {
// 	return &ReturnInstruction{ret: XZR}
// }
// func (i *ReturnInstruction) ToArm() string {
// 	if i.ret == XZR {
// 		return "RET"
// 	}
// 	return fmt.Sprintf("RET\t%s", i.ret.ToArm())
// }
// func (i *ReturnInstruction) String() string {
// 	return "Return " + i.ret.String()
// }

// type CompareInstruction struct {
// }
