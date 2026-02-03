package lexer

import (
	"fmt"
	"golitecc/context"

	"github.com/antlr/antlr4/runtime/Go/antlr/v4"
)

type Lexer interface {
	GetTokenStream() *antlr.CommonTokenStream
	GetErrors() []*context.CompilerError
	ShowTokens()
}

type lexerWrapper struct {
	*antlr.DefaultErrorListener
	antrlLexer *GoliteLexer
	stream     *antlr.CommonTokenStream
	errors     []*context.CompilerError
}

func (lex *lexerWrapper) SyntaxError(recognizer antlr.Recognizer, offendingSymbol any, line, column int, msg string, e antlr.RecognitionException) {
	lex.errors = append(lex.errors, &context.CompilerError{
		Line:   line,
		Column: column,
		Msg:    msg,
		Phase:  context.LEXER,
	})
}

func (lexer *lexerWrapper) GetTokenStream() *antlr.CommonTokenStream {
	return lexer.stream
}

func (lexer *lexerWrapper) GetErrors() []*context.CompilerError {
	return lexer.errors
}

func (lexer *lexerWrapper) ShowTokens() {
	stream := lexer.GetTokenStream()
	stream.Fill()
	tokens := stream.GetAllTokens()
	for _, token := range tokens {
		tokenTypeId := token.GetTokenType()
		if tokenTypeId == -1 { // eof
			break
		}
		row := token.GetLine()
		col := token.GetColumn()
		tokenType := lexer.antrlLexer.SymbolicNames[tokenTypeId]
		text := token.GetText()
		fmt.Printf("<%4d,%4d> %10s '%s'\n", row, col, tokenType, text)
	}
}

func NewLexer(inputSourcePath string) Lexer {
	input, _ := antlr.NewFileStream(inputSourcePath)
	lexer := &lexerWrapper{antlr.NewDefaultErrorListener(), nil, nil, nil}
	antlrLexer := NewGoliteLexer(input)
	antlrLexer.RemoveErrorListeners()
	antlrLexer.AddErrorListener(lexer)
	tokenStream := antlr.NewCommonTokenStream(antlrLexer, 0)
	lexer.antrlLexer = antlrLexer
	lexer.stream = tokenStream
	return lexer
}
