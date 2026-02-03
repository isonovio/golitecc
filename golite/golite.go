package main

import (
	"fmt"
	"golite/lexer"
	"golite/parser"
	"os"
)

func main() {
	args := parseArgs()
	lexer := lexer.NewLexer(args.inputSourcePath)
	if args.showTokens {
		lexer.ShowTokens()
	}
	parser := parser.NewParser(lexer)
	ast := parser.Parse()
	if args.showAST && ast != nil {
		fmt.Println(ast)
	}
}

type Args struct {
	inputSourcePath string
	showTokens      bool
	showAST         bool
}

func parseArgs() *Args {
	var args Args
	for _, arg := range os.Args[1:] {
		switch arg {
		case "-l":
			args.showTokens = true
		case "-p":
			args.showAST = true
		default:
			args.inputSourcePath = arg
		}
	}

	if args.inputSourcePath == "" {
		fmt.Printf("%s: [-l] <input-file>\n", os.Args[0])
		os.Exit(1)
	}

	return &args
}
