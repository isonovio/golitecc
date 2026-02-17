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

// if allows, return returnType
// else, return nil
func BinOpAllowType(op BinOp, ty Type) Type {
	switch op {
	case OR, AND:
		switch ty.(type) {
		case *BoolType:
			return BOOL
		default:
			return nil
		}
	case EQ, NEQ:
		switch ty.(type) {
		case *IntType:
			return BOOL
		case *StructPtrType:
			return BOOL
		default:
			return nil
		}
	case GT, LT, GE, LE:
		switch ty.(type) {
		case *IntType:
			return BOOL
		default:
			return nil
		}
	case PLUS, MINUS, MUL, DIV:
		switch ty.(type) {
		case *IntType:
			return INT
		default:
			return nil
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

// if allows, return returnType
// else, return nil
func UnOpAllowType(op UnOp, ty Type) Type {
	switch op {
	case NOT:
		switch ty.(type) {
		case *BoolType:
			return BOOL
		default:
			return nil
		}
	case NEG:
		switch ty.(type) {
		case *IntType:
			return INT
		default:
			return nil
		}
	default:
		panic("invalid unary operator")
	}
}
