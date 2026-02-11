package sa

import (
	"fmt"
	"golite/ast"
	"golite/token"
)

type VariableScope int

const (
	GLOBAL VariableScope = iota
	LOCAL
)

type VariableTableEntry struct {
	Token       *token.Token
	Name        string
	Ty          Type
	Scope       VariableScope
	Occurrences int
}

func NewVariableTableEntry(token *token.Token, name string, ty Type, scope VariableScope) *VariableTableEntry {
	return &VariableTableEntry{token, name, ty, scope, 0}
}

func (s *VariableTableEntry) String() string {
	return s.Name + " " + s.Ty.String()
}

type TypeTableEntry struct {
	token  *token.Token
	name   string
	fields map[string]Type
	ty     Type
}

func NewTypeTableEntry(token *token.Token, fieldDecl []*ast.FieldDecl, name string, ty Type) *TypeTableEntry {
	fields := make(map[string]Type)
	for _, field := range fieldDecl {
		f := field.Ty.String()
		fields[field.Id] = StringToType(&f)
	}
	return &TypeTableEntry{token, name, fields, ty}
}

func (s *TypeTableEntry) String() string {
	return s.name + " " + s.ty.String()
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
		comparableName += parameter.String() + ", "
	}
	if len(parameters) > 0 {
		comparableName += "\b\b"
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

func (st *SymbolTables) GetGlobal() *SymbolTable[*VariableTableEntry] {
	return st.global
}

func (st *SymbolTables) GetFunc() *SymbolTable[*FunctionTableEntry] {
	return st.functions
}

func (st *SymbolTables) GetTypes() *SymbolTable[*TypeTableEntry] {
	return st.types
}

func NewSymbolTables() *SymbolTables {
	return &SymbolTables{
		global:    NewSymbolTable[*VariableTableEntry](nil),
		functions: NewSymbolTable[*FunctionTableEntry](nil),
		types:     NewSymbolTable[*TypeTableEntry](nil)}
}

type SymbolTable[T fmt.Stringer] struct {
	parent *SymbolTable[T]
	table  map[string]T
}

func NewSymbolTable[T fmt.Stringer](parent *SymbolTable[T]) *SymbolTable[T] {
	return &SymbolTable[T]{parent: parent, table: make(map[string]T)}
}

func (st *SymbolTable[T]) String() string {
	entries := ""

	for key, value := range st.table {
		entries += key + ": " + value.String() + "\n"
	}

	return entries
}

// Insert Adds entry to table
func (st *SymbolTable[T]) Insert(id string, entry T) T {
	e, ok := st.table[id]
	if !ok {
		st.table[id] = entry
		return entry
	}
	return e
}

// Contains Checks for existence of id
func (st *SymbolTable[T]) Contains(id string) bool {
	_, ok := st.table[id]
	if !ok {
		if st.parent != nil {
			return st.parent.Contains(id)
		}
	}
	return ok
}
