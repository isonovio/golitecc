package st

import (
	"bytes"
	"fmt"
)

type SymbolTable interface {
	fmt.Stringer

	GetVar(id string) (*VarEntry, bool)
	AddVar(id string) (*VarEntry, bool)

	GetStruct(id string) (*StructEntry, bool)
	AddStruct(id string) (*StructEntry, bool)

	GetFunc(id string) (*FuncEntry, bool)
	AddFunc(id string) (*FuncEntry, bool)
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
		out.WriteString(entry.localTable.String())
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
func (t *GlobalTable) GetVar(id string) (*VarEntry, bool) {
	entry, ok := t.Vars[id]
	if !ok {
		return nil, false
	}
	return entry, true
}
func (t *GlobalTable) GetStruct(id string) (*StructEntry, bool) {
	entry, ok := t.Structs[id]
	if !ok {
		return nil, false
	}
	return entry, true
}
func (t *GlobalTable) GetFunc(id string) (*FuncEntry, bool) {
	entry, ok := t.Funcs[id]
	if !ok {
		return nil, false
	}
	return entry, true
}
func (t *GlobalTable) AddVar(id string) (*VarEntry, bool) {
	if _, ok := t.Vars[id]; ok {
		return nil, false
	}
	entry := NewVarEntry(id, GLOBAL_SCOPE)
	t.Vars[id] = entry
	return entry, true
}
func (t *GlobalTable) AddStruct(id string) (*StructEntry, bool) {
	if _, ok := t.Structs[id]; ok {
		return nil, false
	}
	entry := NewStructEntry(id, GLOBAL_SCOPE)
	t.Structs[id] = entry
	return entry, true
}
func (t *GlobalTable) AddFunc(id string) (*FuncEntry, bool) {
	if _, ok := t.Funcs[id]; ok {
		return nil, false
	}
	localTable := NewLocalTable(t)
	entry := NewFuncEntry(id, localTable, GLOBAL_SCOPE)
	t.Funcs[id] = entry
	return entry, true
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
func (t *LocalTable) GetVar(id string) (*VarEntry, bool) {
	entry, ok := t.Vars[id]
	if ok {
		return entry, true
	}
	if t.parent != nil {
		return t.parent.GetVar(id)
	}
	return nil, false
}
func (t *LocalTable) GetStruct(id string) (*StructEntry, bool) {
	if t.parent != nil {
		return t.parent.GetStruct(id)
	}
	return nil, false
}
func (t *LocalTable) GetFunc(id string) (*FuncEntry, bool) {
	if t.parent != nil {
		return t.parent.GetFunc(id)
	}
	return nil, false
}

func (t *LocalTable) AddVar(id string) (*VarEntry, bool) {
	if _, ok := t.Vars[id]; ok {
		return nil, false
	}
	entry := NewVarEntry(id, LOCAL_SCOPE)
	t.Vars[id] = entry
	return entry, true
}
func (t *LocalTable) AddStruct(id string) (*StructEntry, bool) {
	return nil, false
}
func (t *LocalTable) AddFunc(id string) (*FuncEntry, bool) {
	return nil, false
}
