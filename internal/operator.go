package internal

// ------------ binary ------------

type BinOp int

const (
	OR = iota
	AND
	EQ
	NEQ
	GT
	LT
	GE
	LE
	PLUS
	MINUS
	MUL
	DIV
)

func StrToBinOp(s string) BinOp {
	switch s {
	case "||":
		return OR
	case "&&":
		return AND
	case "==":
		return EQ
	case "!=":
		return NEQ
	case ">":
		return GT
	case "<":
		return LT
	case ">=":
		return GE
	case "<=":
		return LE
	case "+":
		return PLUS
	case "-":
		return MINUS
	case "*":
		return MUL
	case "/":
		return DIV
	default:
		panic("invalid binary operator: " + s)
	}
}

func BinOpString(op BinOp) string {
	switch op {
	case OR:
		return "||"
	case AND:
		return "&&"
	case EQ:
		return "=="
	case NEQ:
		return "!="
	case GT:
		return ">"
	case LT:
		return "<"
	case GE:
		return ">="
	case LE:
		return "<="
	case PLUS:
		return "+"
	case MINUS:
		return "-"
	case MUL:
		return "*"
	case DIV:
		return "/"
	default:
		panic("invalid binary operator")
	}
}

// return binary operator name
// return whether should use icmp
func BinOpLLVM(op BinOp) (string, bool) {
	switch op {
	case OR:
		return "or", false
	case AND:
		return "and", false
	case EQ:
		return "eq", true
	case NEQ:
		return "ne", true
	case GT:
		return "sgt", true
	case LT:
		return "slt", true
	case GE:
		return "sge", true
	case LE:
		return "sle", true
	case PLUS:
		return "add", false
	case MINUS:
		return "sub", false
	case MUL:
		return "mul", false
	case DIV:
		return "sdiv", false
	default:
		panic("invalid binary operator")
	}
}

// returns return type of the expression
// and whether the expression is valid
func BinOpAllowType(op BinOp, ty Type) (Type, bool) {
	switch op {
	case OR, AND:
		switch ty.(type) {
		case *BoolType:
			return BOOL, true
		default:
			return VOID, false
		}
	case EQ, NEQ:
		switch ty.(type) {
		case *IntType:
			return BOOL, true
		case *StructPtrType:
			return BOOL, true
		default:
			return VOID, false
		}
	case GT, LT, GE, LE:
		switch ty.(type) {
		case *IntType:
			return BOOL, true
		default:
			return VOID, false
		}
	case PLUS, MINUS, MUL, DIV:
		switch ty.(type) {
		case *IntType:
			return INT, true
		default:
			return VOID, false
		}
	default:
		panic("invalid binary operator")
	}
}

// ------------ unary ------------

type UnOp int

const (
	NOT = iota
	NEG = 1
)

func StrToUnOp(s string) UnOp {
	switch s {
	case "!":
		return NOT
	case "-":
		return NEG
	default:
		panic("invalid unary operator: " + s)
	}
}

func UnOpString(op UnOp) string {
	switch op {
	case NOT:
		return "!"
	case NEG:
		return "-"
	default:
		panic("invalid unary operator")
	}
}

// returns return type of the expression
// and whether the expression is valid
func UnOpAllowType(op UnOp, ty Type) (Type, bool) {
	switch op {
	case NOT:
		switch ty.(type) {
		case *BoolType:
			return BOOL, true
		default:
			return VOID, false
		}
	case NEG:
		switch ty.(type) {
		case *IntType:
			return INT, true
		default:
			return VOID, false
		}
	default:
		panic("invalid unary operator")
	}
}
