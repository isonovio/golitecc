package compiler

import (
	"fmt"
	"golite/context"
	"golite/ir"
	"golite/lexer"
	"golite/parser"
	"golite/sa"
	"os"
)

type Args struct {
	InputSourcePath     string
	InputSourceFilename string
	TargetTriple        string
	ShowTokens          bool
	ShowAST             bool
	ShowNames           bool
}

func Exec(args *Args) (context.CompilerPhase, []*context.CompilerError) {
	LEXER := lexer.NewLexer(args.InputSourcePath)
	if len(LEXER.GetErrors()) > 0 {
		return context.LEXER, LEXER.GetErrors()
	}
	if args.ShowTokens {
		LEXER.ShowTokens()
	}

	PARSER := parser.NewParser(LEXER)
	ast := PARSER.Parse()
	if len(PARSER.GetErrors()) > 0 {
		return context.PARSER, PARSER.GetErrors()
	}
	if args.ShowAST && ast != nil {
		fmt.Println(ast)
	}

	SYMBOL_RESOLVER := sa.NewSymbolResolver(PARSER.GetErrors())
	st := SYMBOL_RESOLVER.Exec(ast)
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
	if args.ShowNames && st != nil {
		fmt.Println(st)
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

	AST_LOWERER := ir.NewAstLowerer(args.InputSourceFilename, args.TargetTriple, st)
	llvmProgram := AST_LOWERER.Exec(ast)

	llvmProgram.Process()
	print(llvmProgram.ToArm().String())

	SaveToFile(llvmProgram.OutputFilename(), llvmProgram.ToLLVM())

	return context.LLVM, nil
}

func SaveToFile(filename string, text string) error {
	return os.WriteFile(filename, []byte(text), 0o644)
}
