package context

type CompilerPhase int

const (
	LEXER CompilerPhase = iota
	PARSER
	SYMBOL_RESOLVER
	NAME_RESOLVER
	TYPE_RESOLVER
	RETURN_RESOLVER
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
	case TYPE_RESOLVER:
		return "type_resolver"
	case RETURN_RESOLVER:
		return "return_resolver"
	case NONE:
		return "none"
	default:
		panic("Invalid phase found")
	}
}
