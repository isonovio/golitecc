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

func parseArgs(osArgs []string) *compiler.Args {
	var inputSourcePath string
	var showTokens, showAST, showNameResolution bool

	for _, arg := range osArgs {
		switch arg {
		case "-l":
			showTokens = true
		case "-p":
			showAST = true
		case "--name-resolve":
			showNameResolution = true
		default:
			inputSourcePath = arg
		}
	}

	if inputSourcePath == "" {
		fmt.Printf("%s: [-l] <input-file>\n", os.Args[0])
		os.Exit(1)
	}

	return compiler.NewArgs(inputSourcePath, showTokens, showAST, showNameResolution)
}
