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

type TargetFormat int

const (
	LlvmIrStack TargetFormat = iota
	LLvmIrReg
	Arm
)

type Args struct {
	InputSourcePath     string
	InputSourceFilename string
	TargetTriple        string
	TargetFormat        TargetFormat
	OptimizationLevel   int
	ShowTokens          bool
	ShowAST             bool
	ShowNames           bool
}

func Exec(args *Args) (context.CompilerPhase, []*context.CompilerError) {
	phase := context.NONE

	phase = context.LEXER
	Lexer := lexer.NewLexer(args.InputSourcePath)
	if len(Lexer.GetErrors()) > 0 {
		return phase, Lexer.GetErrors()
	}
	if args.ShowTokens {
		Lexer.ShowTokens()
	}

	phase = context.PARSER
	Parser := parser.NewParser(Lexer)
	ast := Parser.Parse()
	if len(Parser.GetErrors()) > 0 {
		return phase, Parser.GetErrors()
	}
	if args.ShowAST && ast != nil {
		fmt.Println(ast)
	}

	phase = context.SYMBOL_RESOLVER
	SymbolResolver := sa.NewSymbolResolver(Parser.GetErrors())
	st := SymbolResolver.Exec(ast)
	if errs := SymbolResolver.GetErrors(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		return phase, errs
	}

	phase = context.NAME_RESOLVER
	NameResolver := sa.NewNameResolver(SymbolResolver.GetErrors(), st)
	NameResolver.Exec(ast)
	if errs := NameResolver.GetErrors(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		return phase, errs
	}
	if args.ShowNames && st != nil {
		fmt.Println(st)
	}

	phase = context.TYPE_RESOLVER
	TypeResolver := sa.NewTypeResolver(NameResolver.GetErrors(), st)
	TypeResolver.Exec(ast)
	if errs := TypeResolver.GetErrors(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		return phase, errs
	}

	phase = context.RETURN_RESOLVER
	ReturnResolver := sa.NewReturnResolver(TypeResolver.GetErrors())
	ReturnResolver.Exec(ast)
	if errs := ReturnResolver.GetErrors(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
		return phase, errs
	}

	phase = context.IR_LOWERING
	AstLowerer := ir.NewAstLowerer(args.InputSourceFilename, args.TargetTriple, st)
	llvmProgram := AstLowerer.Exec(ast)
	if args.TargetFormat == LlvmIrStack {
		SaveToFile(llvmProgram.OutputFilename(), llvmProgram.ToLLVM())
		return phase, nil
	}

	phase = context.TO_SSA
	llvmProgram.ToSSA()
	if args.OptimizationLevel == 1 {
		llvmProgram.Optimize()
	}
	if args.TargetFormat == LLvmIrReg {
		SaveToFile(llvmProgram.OutputFilename(), llvmProgram.ToLLVM())
		return phase, nil
	}

	phase = context.CODE_GEN
	if args.TargetFormat == Arm {
		armProgram := llvmProgram.CodeGen(args.InputSourceFilename)
		SaveToFile(armProgram.Filename(), armProgram.ToArm())
	}

	return phase, nil
}

func SaveToFile(filename string, text string) error {
	return os.WriteFile(filename, []byte(text), 0o644)
}
