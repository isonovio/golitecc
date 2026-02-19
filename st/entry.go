package st

import (
	"bytes"
	"fmt"
	"golite/internal"
	"golite/token"
)

type SymbolEntry interface {
	fmt.Stringer
	isSymbolEntry()
}

// ------------ scope ------------

type SymbolScope int

const (
	GLOBAL_SCOPE SymbolScope = iota
	LOCAL_SCOPE
)

// ------------ VarEntry ------------

type VarEntry struct {
	Def      *token.Token
	Name     string
	Ty       internal.Type
	Scope    SymbolScope
	NumOccur int
}

func (s *VarEntry) String() string {
	return "var " + s.Name + " " + s.Ty.String()
}
func (*VarEntry) isSymbolEntry() {}

// ------------ StructEntry ------------

type StructEntry struct {
	Def        *token.Token
	Name       string
	Fields     map[string]internal.Type
	FieldNames []string
	Scope      SymbolScope
	NumOccur   int
}

func (s *StructEntry) String() string {
	var out bytes.Buffer
	out.WriteString("type " + s.Name + " struct {")
	for _, field := range s.FieldNames {
		out.WriteString(field + " " + s.Fields[field].String() + ", ")
	}
	if len(s.Fields) > 0 {
		out.WriteString("\b\b")
	}
	out.WriteString("}")
	return out.String()
}

// ------------ FuncEntry ------------

type FuncEntry struct {
	Def        *token.Token
	Name       string
	Params     map[string]internal.Type
	ParamNames []string
	ReturnType internal.Type
	LocalTable *LocalTable
	Scope      SymbolScope
	NumOccur   int
}

func (f *FuncEntry) String() string {
	var out bytes.Buffer
	out.WriteString("func " + f.Name + "(")
	for _, param := range f.ParamNames {
		out.WriteString(param + " " + f.Params[param].String() + ", ")
	}
	if len(f.Params) > 0 {
		out.WriteString("\b\b")
	}
	out.WriteString(")")
	if f.ReturnType != nil {
		out.WriteString(" " + f.ReturnType.String())
	}
	return out.String()
}
