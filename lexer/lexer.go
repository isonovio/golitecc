package lexer

import (
	"fmt"

	"github.com/antlr/antlr4/runtime/Go/antlr/v4"
)

type Lexer interface {
	GetTokenStream() *antlr.CommonTokenStream
	ShowTokens()
}

type lexerWrapper struct {
	antrlLexer *GoliteLexer
	stream     *antlr.CommonTokenStream
}

func (lexer *lexerWrapper) GetTokenStream() *antlr.CommonTokenStream {
	return lexer.stream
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
		fmt.Printf("[<%4d,%4d> %10s '%s']\n", row, col, tokenType, text)
	}
}

func NewLexer(inputSourcePath string) Lexer {
	input, _ := antlr.NewFileStream(inputSourcePath)

	antlrLexer := NewGoliteLexer(input)
	tokenStream := antlr.NewCommonTokenStream(antlrLexer, 0)
	lexer := &lexerWrapper{antlrLexer, tokenStream}
	return lexer
}
