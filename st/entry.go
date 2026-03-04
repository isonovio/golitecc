package st

import (
	"fmt"
	"golite/internal"
	"strings"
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
	id    string
	ty    internal.Type
	scope SymbolScope
}

func (v *VarEntry) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewVarEntry(id string, scope SymbolScope) *VarEntry {
	return &VarEntry{
		id:    id,
		ty:    nil,
		scope: scope,
	}
}
func (e *VarEntry) SetType(ty internal.Type) {
	e.ty = ty
}
func (e *VarEntry) GetType() internal.Type {
	return e.ty
}
func (s *VarEntry) String() string {
	return "var " + s.id + " " + s.ty.String()
}
func (*VarEntry) isSymbolEntry() {}

// ------------ StructEntry ------------

type StructEntry struct {
	id         string
	ptrTy      *internal.StructPtrType
	fields     map[string]internal.Type
	fieldNames []string
	scope      SymbolScope
}

func (s *StructEntry) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewStructEntry(id string, scope SymbolScope) *StructEntry {
	return &StructEntry{
		id:         id,
		ptrTy:      internal.NewStructPtrType(id),
		fields:     make(map[string]internal.Type),
		fieldNames: []string{},
		scope:      scope,
	}
}
func (e *StructEntry) AddField(id string) bool {
	if _, ok := e.fields[id]; ok {
		return false
	}
	e.fields[id] = nil
	e.fieldNames = append(e.fieldNames, id)
	return true
}
func (e *StructEntry) SetFieldType(id string, ty internal.Type) {
	e.fields[id] = ty
}
func (e *StructEntry) GetPtrType() *internal.StructPtrType {
	return e.ptrTy
}
func (e *StructEntry) GetFields() []string {
	return e.fieldNames
}
func (e *StructEntry) GetField(id string) (internal.Type, bool) {
	if ty, ok := e.fields[id]; ok {
		return ty, true
	} else {
		return nil, false
	}
}
func (s *StructEntry) String() string {
	var out strings.Builder
	out.WriteString("type " + s.id + " struct {")
	fields := make([]string, len(s.fieldNames))
	for i, field := range s.fieldNames {
		fields[i] = fmt.Sprintf("%s %s", field, s.fields[field].String())
	}
	out.WriteString(strings.Join(fields, ", "))
	out.WriteString("}")
	return out.String()
}

// ------------ FuncEntry ------------

type FuncEntry struct {
	id         string
	args       map[string]internal.Type
	argNames   []string
	retTy      internal.Type
	localTable *LocalTable
	scope      SymbolScope
}

func (f *FuncEntry) ToArm() string {
	//TODO implement me
	panic("implement me")
}

func NewFuncEntry(id string, localTable *LocalTable, scope SymbolScope) *FuncEntry {
	return &FuncEntry{
		id:         id,
		args:       make(map[string]internal.Type),
		argNames:   []string{},
		retTy:      nil,
		localTable: localTable,
		scope:      scope,
	}
}
func (e *FuncEntry) SetRetType(retTy internal.Type) {
	e.retTy = retTy
}
func (e *FuncEntry) AddArg(id string) bool {
	if _, ok := e.args[id]; ok {
		return false
	}
	e.args[id] = nil
	e.argNames = append(e.argNames, id)
	e.localTable.AddVar(id)
	return true
}
func (e *FuncEntry) GetArgType(id string) internal.Type {
	return e.args[id]
}
func (e *FuncEntry) SetArgType(id string, ty internal.Type) {
	e.args[id] = ty
	entry, _ := e.localTable.GetVar(id)
	entry.SetType(ty)
}
func (e *FuncEntry) GetArgTypes() []internal.Type {
	argTypes := make([]internal.Type, len(e.argNames))
	for i, arg := range e.argNames {
		argTypes[i] = e.args[arg]
	}
	return argTypes
}
func (e *FuncEntry) GetLocalTable() *LocalTable {
	return e.localTable
}
func (e *FuncEntry) GetRetType() internal.Type {
	return e.retTy
}
func (f *FuncEntry) String() string {
	var out strings.Builder
	out.WriteString("func " + f.id + "(")
	args := make([]string, len(f.argNames))
	for i, arg := range f.argNames {
		args[i] = fmt.Sprintf("%s %s", arg, f.args[arg].String())
	}
	out.WriteString(strings.Join(args, ", "))
	out.WriteString(")")
	if f.retTy != internal.VOID {
		out.WriteString(" " + f.retTy.String())
	}
	return out.String()
}
