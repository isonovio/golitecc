package parser

import (
	"fmt"
	"golite/ast"
	"golite/context"
	"golite/lexer"

	"github.com/antlr/antlr4/runtime/Go/antlr/v4"
)

type Parser interface {
	Parse() *ast.Program
	GetErrors() []*context.CompilerError
}

type parserWrapper struct {
	*antlr.DefaultErrorListener // Embed default which ensures we fit the interface
	*BaseGoliteParserListener
	antlrParser *GoliteParser
	lexer       lexer.Lexer
	errors      []*context.CompilerError
	nodes       map[string]ast.Node
}

func (parser *parserWrapper) GetErrors() []*context.CompilerError {
	return parser.errors
}

func (parser *parserWrapper) SyntaxError(recognizer antlr.Recognizer, offendingSymbol any, line, column int, msg string, e antlr.RecognitionException) {
	parser.errors = append(parser.errors, &context.CompilerError{
		Line:   line,
		Column: column,
		Msg:    msg,
		Phase:  context.PARSER,
	})
}

func NewParser(lexer lexer.Lexer) Parser {
	parser := &parserWrapper{antlr.NewDefaultErrorListener(), &BaseGoliteParserListener{}, nil, lexer, nil, make(map[string]ast.Node)}
	antlrParser := NewGoliteParser(lexer.GetTokenStream())
	antlrParser.RemoveErrorListeners()
	antlrParser.AddErrorListener(parser)
	parser.antlrParser = antlrParser
	return parser
}

func (parser *parserWrapper) Parse() *ast.Program {
	ctx := parser.antlrParser.Program()
	if context.HasErrors(parser.lexer.GetErrors()) ||
		context.HasErrors(parser.GetErrors()) {
		fmt.Println("error")
		return nil
	}
	if ctx != nil {
		fmt.Println("success")
	}
	fmt.Println("failed")
	// antlr.ParseTreeWalkerDefault.Walk(parser, ctx)
	// _, _, key := GetTokenInfo(ctx)
	// return parser.nodes[key].(*ast.Program)
	return nil
}

// ------------ LISTENER IMPL ------------

// GetTokenInfo gerates a unique key for each node in the ParserTree
func GetTokenInfo(ctx antlr.ParserRuleContext) (int, int, string) {
	line := ctx.GetStart().GetLine()
	column := ctx.GetStart().GetColumn()
	key := fmt.Sprintf("%d,%d", line, column)
	return line, column, key
}
