package main

import (
	"fmt"
	"golite/compiler"
	"os"
)

func main() {
	args := parseArgs(os.Args[1:])
	compiler.Exec(args)
}

const usage = "[-l] [-ast] [-names] <input-file>"

func parseArgs(osArgs []string) *compiler.Args {
	args := compiler.Args{InputSourcePath: "", ShowTokens: false, ShowAST: false, ShowNames: false}

	for _, arg := range osArgs {
		switch arg {
		case "-l":
			args.ShowTokens = true
		case "-ast":
			args.ShowAST = true
		case "-names":
			args.ShowNames = true
		default:
			args.InputSourcePath = arg
		}
	}

	if args.InputSourcePath == "" {
		fmt.Printf("usage: %s: %s\n", os.Args[0], usage)
		os.Exit(1)
	}

	return &args
}
