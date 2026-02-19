package st

import (
	"bytes"
	"fmt"
	"golite/internal"
	"golite/token"
)

type SymbolTable interface {
	fmt.Stringer

	GetVar(id string) *VarEntry
	GetStruct(id string) *StructEntry
	GetFunc(id string) *FuncEntry

	// return if the symbol was added successfully
	AddVar(id string, tok *token.Token, ty internal.Type) bool
	AddStruct(id string, tok *token.Token, fields map[string]internal.Type, fieldNames []string) bool
	AddFunc(id string, tok *token.Token, params map[string]internal.Type, paramNames []string, returnType internal.Type, localTable *LocalTable) bool
}

// ------------ global table ------------

type GlobalTable struct {
	Vars    map[string]*VarEntry
	Structs map[string]*StructEntry
	Funcs   map[string]*FuncEntry
}

func (t *GlobalTable) String() string {
	var out bytes.Buffer
	for _, entry := range t.Vars {
		out.WriteString(entry.String() + "\n")
	}
	out.WriteString("\n")
	for _, entry := range t.Structs {
		out.WriteString(entry.String() + "\n")
	}
	out.WriteString("\n")
	for _, entry := range t.Funcs {
		out.WriteString(entry.String() + "\n")
		out.WriteString(entry.LocalTable.String())
	}
	return out.String()
}
func NewGlobalTable() *GlobalTable {
	return &GlobalTable{
		Vars:    make(map[string]*VarEntry),
		Structs: make(map[string]*StructEntry),
		Funcs:   make(map[string]*FuncEntry),
	}
}
func (t *GlobalTable) GetVar(id string) *VarEntry {
	if entry, ok := t.Vars[id]; ok {
		return entry
	}
	return nil
}
func (t *GlobalTable) GetStruct(id string) *StructEntry {
	if entry, ok := t.Structs[id]; ok {
		return entry
	}
	return nil
}
func (t *GlobalTable) GetFunc(id string) *FuncEntry {
	if entry, ok := t.Funcs[id]; ok {
		return entry
	}
	return nil
}
func (t *GlobalTable) AddVar(id string, tok *token.Token, ty internal.Type) bool {
	if _, ok := t.Vars[id]; ok {
		return false
	}
	entry := &VarEntry{
		Def:      tok,
		Name:     id,
		Ty:       ty,
		Scope:    GLOBAL_SCOPE,
		NumOccur: 0,
	}
	t.Vars[id] = entry
	return true
}
func (t *GlobalTable) AddStruct(id string, tok *token.Token, fields map[string]internal.Type, fieldNames []string) bool {
	if _, ok := t.Structs[id]; ok {
		return false
	}
	entry := &StructEntry{
		Def:        tok,
		Name:       id,
		Fields:     fields,
		FieldNames: fieldNames,
		Scope:      GLOBAL_SCOPE,
		NumOccur:   0,
	}
	t.Structs[id] = entry
	return true
}
func (t *GlobalTable) AddFunc(id string, tok *token.Token, params map[string]internal.Type, paramNames []string, returnType internal.Type, localTable *LocalTable) bool {
	if _, ok := t.Funcs[id]; ok {
		return false
	}
	entry := &FuncEntry{
		Def:        tok,
		Name:       id,
		Params:     params,
		ParamNames: paramNames,
		ReturnType: returnType,
		LocalTable: localTable,
	}
	t.Funcs[id] = entry
	return true
}

// ------------ local table ------------

type LocalTable struct {
	parent SymbolTable
	Vars   map[string]*VarEntry
}

func NewLocalTable(parent SymbolTable) *LocalTable {
	return &LocalTable{
		parent: parent,
		Vars:   make(map[string]*VarEntry),
	}
}
func (t *LocalTable) String() string {
	var out bytes.Buffer
	for _, entry := range t.Vars {
		out.WriteString("    " + entry.String() + "\n")
	}
	return out.String()
}
func (t *LocalTable) GetVar(id string) *VarEntry {
	entry, ok := t.Vars[id]
	if ok {
		return entry
	}
	if t.parent != nil {
		return t.parent.GetVar(id)
	}
	return nil
}
func (t *LocalTable) GetStruct(id string) *StructEntry {
	if t.parent != nil {
		return t.parent.GetStruct(id)
	}
	return nil
}
func (t *LocalTable) GetFunc(id string) *FuncEntry {
	if t.parent != nil {
		return t.parent.GetFunc(id)
	}
	return nil
}

func (t *LocalTable) AddVar(id string, tok *token.Token, ty internal.Type) bool {
	if _, ok := t.Vars[id]; ok {
		return false
	}
	entry := &VarEntry{
		Def:      tok,
		Name:     id,
		Ty:       ty,
		Scope:    GLOBAL_SCOPE,
		NumOccur: 0,
	}
	t.Vars[id] = entry
	return true
}
func (t *LocalTable) AddStruct(id string, tok *token.Token, fields map[string]internal.Type, fieldNames []string) bool {
	return false
}
func (t *LocalTable) AddFunc(id string, tok *token.Token, params map[string]internal.Type, paramNames []string, returnType internal.Type, localTable *LocalTable) bool {
	return false
}
