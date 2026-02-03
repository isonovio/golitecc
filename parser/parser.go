package parser

import (
	"fmt"
	"golitecc/lexer"

	"github.com/antlr/antlr4/runtime/Go/antlr/v4"
)

type Parser interface {
	Parse() bool
	PrintParseTree()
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

func (parser *parseWrapper) PrintParseTree() {
	listener := &CustomListener{parser: parser.antlrParser}
	antlr.ParseTreeWalkerDefault.Walk(listener, parser.antlrParser.Program())
}

// CustomListener extends the base listener
type CustomListener struct {
	*BaseGoliteParserListener // Embedded base listener
	parser                    *GoliteParser
}

// EnterEveryRule is called when entering any rule
func (l *CustomListener) EnterEveryRule(ctx antlr.ParserRuleContext) {
	// Fetch rule name and node text
	ruleIndex := ctx.GetRuleIndex()
	ruleName := l.parser.RuleNames[ruleIndex] // Get the name of the rule
	nodeText := ctx.GetText()                 // Get the value of the node

	// Print rule name (node type) and value (node text)
	fmt.Printf("Node Type: %s, Node Value: %s\n", ruleName, nodeText)
}
