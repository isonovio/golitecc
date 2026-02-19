package main

import (
	"fmt"
	"golite/compiler"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	args := parseArgs(os.Args[1:])
	compiler.Exec(args)
}

const usage = "[-l] [-ast] [-names] [-target=<target-triple>] <input-file>"

func parseArgs(osArgs []string) *compiler.Args {
	args := compiler.Args{
		InputSourcePath:     "",
		InputSourceFilename: "",
		TargetTriple:        "x86_64-linux-gnu",
		ShowTokens:          false,
		ShowAST:             false,
		ShowNames:           false,
	}

	for _, arg := range osArgs {
		if arg == "-l" {
			args.ShowTokens = true
		} else if arg == "-ast" {
			args.ShowAST = true
		} else if arg == "-names" {
			args.ShowNames = true
		} else if target, ok := strings.CutPrefix(arg, "-target="); ok {
			args.TargetTriple = target
		} else {
			args.InputSourcePath = arg
			base := filepath.Base(arg)
			args.InputSourceFilename = strings.TrimSuffix(base, filepath.Ext(base))
		}
	}

	if args.InputSourcePath == "" {
		fmt.Printf("usage: %s: %s\n", os.Args[0], usage)
		os.Exit(1)
	}

	return &args
}
