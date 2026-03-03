package context

type CompilerPhase int

const (
	NONE CompilerPhase = iota
	LEXER
	PARSER
	SYMBOL_RESOLVER
	NAME_RESOLVER
	TYPE_RESOLVER
	RETURN_RESOLVER
	IR_LOWERING
	TO_SSA
	CODE_GEN
)

func CompilerPhaseString(phase CompilerPhase) string {
	switch phase {
	case NONE:
		return "none"
	case LEXER:
		return "lexer"
	case PARSER:
		return "parser"
	case SYMBOL_RESOLVER:
		return "symbol-resolver"
	case NAME_RESOLVER:
		return "name-resolver"
	case TYPE_RESOLVER:
		return "type-resolver"
	case RETURN_RESOLVER:
		return "return-resolver"
	case IR_LOWERING:
		return "ir-lowering"
	case TO_SSA:
		return "to-ssa"
	case CODE_GEN:
		return "code-gen"
	default:
		panic("Invalid phase found")
	}
}
