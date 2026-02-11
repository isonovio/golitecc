package compiler

import (
	"fmt"
	"golite/context"
	"golite/lexer"
	"golite/parser"
	"golite/sa"
)

type Args struct {
	InputSourcePath    string
	ShowTokens         bool
	ShowAST            bool
	ShowNameResolution bool
}

func NewArgs(src string, token bool, ast bool, nameResolver bool) *Args {
	return &Args{
		InputSourcePath:    src,
		ShowTokens:         token,
		ShowAST:            ast,
		ShowNameResolution: nameResolver,
	}
}

func Exec(args *Args) (context.CompilerPhase, []*context.CompilerError) {
	LEXER := lexer.NewLexer(args.InputSourcePath)
	if args.ShowTokens {
		LEXER.ShowTokens()
	}
	if len(LEXER.GetErrors()) > 0 {
		return context.LEXER, LEXER.GetErrors()
	}

	PARSER := parser.NewParser(LEXER)
	ast := PARSER.Parse()
	if args.ShowAST && ast != nil {
		fmt.Println(ast)
	}
	if len(PARSER.GetErrors()) > 0 {
		return context.PARSER, PARSER.GetErrors()
	}

	st := sa.NewSymbolTables()
	nr := sa.NewNameResolver(PARSER.GetErrors(), st)
	nr.ResolveAST(ast)
	if args.ShowNameResolution {
		fmt.Println(st.GetTypes())
		fmt.Println(st.GetGlobal())
		fmt.Println(st.GetFunc())

		if len(nr.GetErrors()) > 0 {
			for _, err := range nr.Errors {
				fmt.Println(err)
			}
			return context.NAME_CHECK, nr.GetErrors()
		}
	}

	return context.NAME_CHECK, nil
}

