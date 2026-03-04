package st

import (
	"fmt"
	"strings"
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
	vars    map[string]*VarEntry
	structs map[string]*StructEntry
	funcs   map[string]*FuncEntry
}

func (t *GlobalTable) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func (t *GlobalTable) String() string {
	var out strings.Builder
	for _, entry := range t.vars {
		out.WriteString(entry.String() + "\n")
	}
	out.WriteString("\n")
	for _, entry := range t.structs {
		out.WriteString(entry.String() + "\n")
	}
	out.WriteString("\n")
	for _, entry := range t.funcs {
		out.WriteString(entry.String() + "\n")
		out.WriteString(entry.localTable.String())
	}
	return out.String()
}
func NewGlobalTable() *GlobalTable {
	return &GlobalTable{
		vars:    make(map[string]*VarEntry),
		structs: make(map[string]*StructEntry),
		funcs:   make(map[string]*FuncEntry),
	}
}
func (t *GlobalTable) GetVar(id string) (*VarEntry, bool) {
	entry, ok := t.vars[id]
	if !ok {
		return nil, false
	}
	return entry, true
}
func (t *GlobalTable) GetStruct(id string) (*StructEntry, bool) {
	entry, ok := t.structs[id]
	if !ok {
		return nil, false
	}
	return entry, true
}
func (t *GlobalTable) GetFunc(id string) (*FuncEntry, bool) {
	entry, ok := t.funcs[id]
	if !ok {
		return nil, false
	}
	return entry, true
}
func (t *GlobalTable) AddVar(id string) (*VarEntry, bool) {
	if _, ok := t.vars[id]; ok {
		return nil, false
	}
	entry := NewVarEntry(id, GLOBAL_SCOPE)
	t.vars[id] = entry
	return entry, true
}
func (t *GlobalTable) AddStruct(id string) (*StructEntry, bool) {
	if _, ok := t.structs[id]; ok {
		return nil, false
	}
	entry := NewStructEntry(id, GLOBAL_SCOPE)
	t.structs[id] = entry
	return entry, true
}
func (t *GlobalTable) AddFunc(id string) (*FuncEntry, bool) {
	if _, ok := t.funcs[id]; ok {
		return nil, false
	}
	localTable := NewLocalTable(t)
	entry := NewFuncEntry(id, localTable, GLOBAL_SCOPE)
	t.funcs[id] = entry
	return entry, true
}

// ------------ local table ------------

type LocalTable struct {
	parent SymbolTable
	vars   map[string]*VarEntry
}

func (t *LocalTable) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewLocalTable(parent SymbolTable) *LocalTable {
	return &LocalTable{
		parent: parent,
		vars:   make(map[string]*VarEntry),
	}
}
func (t *LocalTable) String() string {
	var out strings.Builder
	for _, entry := range t.vars {
		out.WriteString("    " + entry.String() + "\n")
	}
	return out.String()
}
func (t *LocalTable) GetVar(id string) (*VarEntry, bool) {
	entry, ok := t.vars[id]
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
	if _, ok := t.vars[id]; ok {
		return nil, false
	}
	entry := NewVarEntry(id, LOCAL_SCOPE)
	t.vars[id] = entry
	return entry, true
}
func (t *LocalTable) AddStruct(id string) (*StructEntry, bool) {
	return nil, false
}
func (t *LocalTable) AddFunc(id string) (*FuncEntry, bool) {
	return nil, false
}
