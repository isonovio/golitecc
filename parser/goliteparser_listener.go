// Code generated from ./grammars/GoliteParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package parser // GoliteParser
import "github.com/antlr4-go/antlr/v4"

// GoliteParserListener is a complete listener for a parse tree produced by GoliteParser.
type GoliteParserListener interface {
	antlr.ParseTreeListener

	// EnterProgram is called when entering the program production.
	EnterProgram(c *ProgramContext)

	// ExitProgram is called when exiting the program production.
	ExitProgram(c *ProgramContext)
}
