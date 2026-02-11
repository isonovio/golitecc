package sa

import (
	"fmt"
	"golite/token"
)

type VariableScope int

const (
	GLOBAL VariableScope = iota
	LOCAL
)

type VariableTableEntry struct {
	token       *token.Token
	name        string
	ty          Type
	scope       VariableScope
	occurrences int
}

func NewVariableTableEntry(token *token.Token, name string, ty Type, scope VariableScope) *VariableTableEntry {
	return &VariableTableEntry{token, name, ty, scope, 0}
}

func (s *VariableTableEntry) String() string {
	return s.name
}

type TypeTableEntry struct {
	token *token.Token
	name  string
	ty    Type
}

func NewTypeTableEntry(token *token.Token, name string, ty Type) *TypeTableEntry {
	return &TypeTableEntry{token, name, ty}
}

func (s *TypeTableEntry) String() string {
	return s.name
}

type FunctionTableEntry struct {
	token          *token.Token
	name           string
	comparableName string
	returnType     Type
	parameters     []*VariableTableEntry
	symbolTable    *SymbolTable[*VariableTableEntry]
}

func NewFunctionTableEntry(token *token.Token, name string, returnType Type,
	parameters []*VariableTableEntry, localSymbolTable *SymbolTable[*VariableTableEntry]) *FunctionTableEntry {
	comparableName := name + "("
	for _, parameter := range parameters {
		comparableName += parameter.String()
	}
	comparableName += ")"
	return &FunctionTableEntry{token, name, comparableName, returnType, parameters, localSymbolTable}
}

func (s *FunctionTableEntry) String() string {
	return s.comparableName
}

type SymbolTables struct {
	global    *SymbolTable[*VariableTableEntry]
	functions *SymbolTable[*FunctionTableEntry]
	types     *SymbolTable[*TypeTableEntry]
}

type SymbolTable[T fmt.Stringer] struct {
	parent *SymbolTable[T]
	table  map[string]T
}

func NewSymbolTable[T fmt.Stringer](parent *SymbolTable[T]) *SymbolTable[T] {
	return &SymbolTable[T]{parent: parent, table: make(map[string]T)}
}

// Insert Adds entry to table
func (st *SymbolTable[T]) Insert(id string, entry T) {
	_, ok := st.table[id]
	if !ok {
		st.table[id] = entry
	}
}

// Contains Checks for existence of id
func (st *SymbolTable[T]) Contains(id string) bool {
	_, ok := st.table[id]
	return ok
}
