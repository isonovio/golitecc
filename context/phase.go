package context

type CompilerPhase int

const (
	LEXER CompilerPhase = iota
	PARSER
	SYMBOL_RESOLVER
	NAME_RESOLVER
	TYPE_CHECK
	LLVM
	NONE
)

func CompilerPhaseString(phase CompilerPhase) string {
	switch phase {
	case LEXER:
		return "lexer"
	case PARSER:
		return "parser"
	case SYMBOL_RESOLVER:
		return "symbol_resolver"
	case NAME_RESOLVER:
		return "name_resolver"
	case TYPE_CHECK:
		return "type_check"
	case LLVM:
		return "llvm"
	case NONE:
		return "none"
	default:
		panic("Invalid phase found")
	}
}
