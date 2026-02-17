package compiler

import (
	"fmt"
	"golite/context"
	"golite/lexer"
	"golite/llvm"
	"golite/parser"
	"golite/sa"
)

type Args struct {
	InputSourcePath string
	ShowTokens      bool
	ShowAST         bool
	ShowNames       bool
	TargetTriplet   string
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

	SYMBOL_RESOLVER := sa.NewSymbolResolver(PARSER.GetErrors())
	st := SYMBOL_RESOLVER.Exec(ast)
	if args.ShowNames && st != nil {
		fmt.Println(st)
	}
	if errs := SYMBOL_RESOLVER.GetErrors(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		return context.SYMBOL_RESOLVER, errs
	}

	NAME_RESOLVER := sa.NewNameResolver(SYMBOL_RESOLVER.GetErrors(), st)
	NAME_RESOLVER.Exec(ast)
	if errs := NAME_RESOLVER.GetErrors(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		return context.NAME_RESOLVER, errs
	}

	TYPE_RESOLVER := sa.NewTypeResolver(NAME_RESOLVER.GetErrors(), st)
	TYPE_RESOLVER.Exec(ast)
	if errs := TYPE_RESOLVER.GetErrors(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		return context.TYPE_RESOLVER, errs
	}

	RETURN_RESOLVER := sa.NewReturnResolver(TYPE_RESOLVER.GetErrors())
	RETURN_RESOLVER.Exec(ast)
	if errs := RETURN_RESOLVER.GetErrors(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		return context.RETURN_RESOLVER, errs
	}

	var TARGET_TRIPLET string
	if args.TargetTriplet == "" {
		TARGET_TRIPLET = "x86_64-linux-gnu"
	} else {
		TARGET_TRIPLET = args.TargetTriplet
	}
	LLVM := llvm.NewControlFlowGraph(RETURN_RESOLVER.GetErrors(), args.InputSourcePath, TARGET_TRIPLET)
	LLVM.Exec(ast, st)
	if errs := LLVM.GetErrors(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		return context.LLVM, errs
	}
	println(LLVM.String())

	return context.LLVM, nil
	// 	if len(nr.GetErrors()) > 0 {
	// 		for _, err := range nr.Errors {
	// 			fmt.Println(err)
	// 		}
	// 		return context.NAME_CHECK, nr.GetErrors()
	// 	}
	// }

	// return context.NAME_CHECK, nil
}
