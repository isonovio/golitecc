package parser

import "golitecc/lexer"

type Parser interface {
	Parse() bool
}

type parseWrapper struct {
	antlrParser *GoliteParser
	lexer       lexer.Lexer
}

func (parser *parseWrapper) Parse() bool {
	if parser.antlrParser.Program() != nil {
		return true
	}
	return false
}

func NewParser(lexer lexer.Lexer) Parser {
	antlrParser := NewGoliteParser(lexer.GetTokenStream())
	parser := &parseWrapper{antlrParser, lexer}
	return parser
}
