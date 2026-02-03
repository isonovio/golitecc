package main

import (
	"fmt"
	"golitecc/lexer"
	"golitecc/parser"
	"os"
)

func main() {
	inputSourcePath := os.Args[1]
	lexer := lexer.NewLexer(inputSourcePath)
	lexer.ShowTokens()
	parser := parser.NewParser(lexer)
	fmt.Println(parser.Parse())
	parser.PrintParseTree()
}
