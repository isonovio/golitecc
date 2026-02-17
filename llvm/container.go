package llvm

import (
	"fmt"
	"golite/ast"
	"golite/context"
	"golite/internal"
	"golite/st"
	"strings"
)

var currentRegister int = 0
var currentLabel int = 0

func NextAvailableLabel() string {
	currentLabel++
	return fmt.Sprintf("L%d", currentLabel)
}

func NextAvalibleRegister() int {
	currentRegister++
	return currentRegister
}

func ResolveInternalTypeInvocationName(name string) string {
	return fmt.Sprintf("%%struct.%s*", name)
}

type LLVMAccessor interface {
	LLVMDeclaration() string //What you call to write type
	LLVMInvocation() string  //What you call to write type
}

type Register struct {
	reg string
	ty  LLVMAccessor
}

type Literal struct {
	lit string
	ty  LLVMAccessor
}

func NewRegister(register string, ty LLVMAccessor) *Register {
	return &Register{reg: register, ty: ty}
}

func (r *Register) LLVMDeclaration() string {
	return r.reg
}
func (r *Register) LLVMInvocation() string {
	return r.reg
}

func NewLiteral(literal string, ty LLVMAccessor) *Literal {
	return &Literal{lit: literal, ty: ty}
}

func (r *Literal) LLVMDeclaration() string {
	return r.lit
}
func (r *Literal) LLVMInvocation() string {
	return r.lit
}

type StructDecl struct {
	StructEntry   *st.StructEntry
	formattedName string
	Types         []string
}

type BuiltInDecl struct {
	llvmName string
}

var I64 = &BuiltInDecl{"i64"}
var I32 = &BuiltInDecl{"i32"}
var I16 = &BuiltInDecl{"i16"}
var I8 = &BuiltInDecl{"i8"}
var I1 = &BuiltInDecl{"i1"}
var VOID = &BuiltInDecl{"void"}

func (d *BuiltInDecl) LLVMDeclaration() string {
	return d.llvmName
}

func (d *BuiltInDecl) LLVMInvocation() string {
	return d.llvmName
}

func (d *StructDecl) LLVMDeclaration() string {
	return fmt.Sprintf("%s = type {%s}", d.formattedName, RecursiveTypeDeclaration(d.Types))
}

func (d *StructDecl) LLVMInvocation() string {
	return fmt.Sprintf("%s*", d.formattedName)
}

func NewStructDecl(structEntry *st.StructEntry) *StructDecl {
	return &StructDecl{structEntry, fmt.Sprintf("%%struct.%s", structEntry.Name),
		ResolveTypesDeclLLVMFromSt(structEntry.Fields)}
}

func RecursiveTypeDeclaration(types []string) string {
	var result string
	for _, t := range types {
		result += t + ", "
	}
	if len(types) > 0 {
		result += "\b\b"
	}
	return result
}

func ResolveTypeDeclLLVMFromSt(value internal.Type) string {
	switch value.String() {
	case internal.BOOL.String():
		return I64.LLVMInvocation()
	case internal.INT.String():
		return I64.LLVMInvocation()
	default:
		return ResolveInternalTypeInvocationName(value.String()[1:])
	}
}

func ResolveTypesDeclLLVMFromSt(i map[string]internal.Type) []string {
	var resolved []string
	for _, value := range i {
		resolved = append(resolved, ResolveTypeDeclLLVMFromSt(value))
	}
	return resolved
}

type GlobalVariable struct {
	variableEntry *st.VarEntry
	formattedName string
	ty            string
	value         string
}

func (v *GlobalVariable) LLVMDeclaration() string {
	return fmt.Sprintf("%s = common global %s %s", v.formattedName, v.ty, v.value)
}

func (v *GlobalVariable) LLVMInvocation() string {
	return v.formattedName
}

func NewGlobalVariable(variableEntry *st.VarEntry, value string) *GlobalVariable {
	return &GlobalVariable{variableEntry, fmt.Sprintf("@%s", variableEntry.Name),
		ResolveTypeDeclLLVMFromSt(variableEntry.Ty), value}
}

type FunctionDeclaration struct {
	retTy      string
	funcName   string
	parameters []string
	block      Block
}

func (fd *FunctionDeclaration) LLVMDeclaration() string {
	var decl string
	decl += fmt.Sprintf("define %s @%s(", fd.retTy, fd.funcName)
	if fd.parameters != nil && len(fd.parameters) > 0 {
		for _, parameter := range fd.parameters {
			decl += fmt.Sprintf("%s, ", parameter)
		}
		decl = decl[:len(decl)-2]
	}
	if fd.block != nil {
		decl += ") {\n"
		decl += fd.block.String()
		decl += "}"
	} else {
		decl += ")"
	}
	return decl
}

func (fd *FunctionDeclaration) LLVMInvocation() string {
	return fmt.Sprintf("@%s", fd.funcName)
}

type LabelDeclaration struct {
	block Block
}

func NewLabelDeclaration(block Block) *LabelDeclaration {
	return &LabelDeclaration{block}
}

func (ld *LabelDeclaration) LLVMDeclaration() string {
	sb := strings.Builder{}
	sb.WriteString(ld.block.GetLabel())
	sb.WriteString(":\n")
	sb.WriteString(ld.block.String())
	return sb.String()
}

func (ld *LabelDeclaration) LLVMInvocation() string {
	return fmt.Sprintf("br label %%%s\n", ld.block.GetLabel())
}

func NewFunctionDeclaration(astDecl *ast.FuncDecl, stDecl *st.FuncEntry,
	labelDecls map[string]*LabelDeclaration) *FunctionDeclaration {
	var retTy string
	if stDecl.ReturnType == nil {
		retTy = "void"
	} else {
		retTy = ResolveTypeDeclLLVMFromSt(stDecl.ReturnType)
	}
	funcDecl := &FunctionDeclaration{retTy, stDecl.Name,
		ResolveTypesDeclLLVMFromSt(stDecl.Params), NewBasicBlock(stDecl.Name, NextAvalibleRegister())}
	ProcessAstStatements(astDecl.Stmts, funcDecl.block, labelDecls)
	return funcDecl
}

func ProcessAstStatements(statements []ast.Statement, block Block, labelDecls map[string]*LabelDeclaration) {
	for _, stmt := range statements {
		switch stmt := stmt.(type) {
		case *ast.CondStmt:
			//Create Then/Else
			then := NewBasicBlock(NextAvailableLabel(), NextAvalibleRegister())
			otherwise := NewBasicBlock(NextAvailableLabel(), NextAvalibleRegister())

			//Register these blocks with the printer - May be redundent
			labelDecls[then.GetLabel()] = NewLabelDeclaration(then)
			labelDecls[otherwise.GetLabel()] = NewLabelDeclaration(otherwise)

			//Recursively Build on Then/Else
			ProcessAstStatements(stmt.Then, then, labelDecls)
			ProcessAstStatements(stmt.Else, otherwise, labelDecls)

			//Add build branches to control block as child.
			block.AddBranch(stmt, then, otherwise)
		case *ast.LoopStmt:
			loop := NewBasicBlock(NextAvailableLabel(), NextAvalibleRegister())
			labelDecls[loop.GetLabel()] = NewLabelDeclaration(loop)
			ProcessAstStatements(stmt.Body, loop, labelDecls)

			block.AddLoop(stmt, loop)
		default:
			block.AddStatement(stmt)
		}
	}
}

var CMALLOC FunctionDeclaration = FunctionDeclaration{I8.LLVMInvocation() + "*", "malloc",
	append(make([]string, 0), I32.LLVMInvocation()), nil}
var CFREE FunctionDeclaration = FunctionDeclaration{I8.LLVMInvocation(), "free",
	append(make([]string, 0), I8.LLVMInvocation()+"*"), nil}
var CPRINTF FunctionDeclaration = FunctionDeclaration{I8.LLVMInvocation(), "printf",
	append(make([]string, 0), I8.LLVMInvocation(), "..."), nil}
var CSCANF FunctionDeclaration = FunctionDeclaration{I8.LLVMInvocation(), "scanf",
	append(make([]string, 0), I8.LLVMInvocation(), "..."), nil}

type Program struct {
	SourceFilename string
	TargetTriplet  string

	TypeDeclarations     map[string]LLVMAccessor
	VariableDeclarations map[string]LLVMAccessor
	FunctionDeclarations map[string]*FunctionDeclaration
	LabelDeclarations    map[string]*LabelDeclaration
	CFuncDeclarations    map[string]*FunctionDeclaration

	errors []*context.CompilerError
}

func NewControlFlowGraph(errors []*context.CompilerError, sourceFilename string, targetTriplet string) *Program {
	return &Program{SourceFilename: sourceFilename,
		TargetTriplet:        targetTriplet,
		TypeDeclarations:     make(map[string]LLVMAccessor),
		VariableDeclarations: make(map[string]LLVMAccessor),
		FunctionDeclarations: make(map[string]*FunctionDeclaration),
		LabelDeclarations:    make(map[string]*LabelDeclaration),
		CFuncDeclarations:    make(map[string]*FunctionDeclaration),
		errors:               errors}
}

func (graph *Program) GetErrors() []*context.CompilerError {
	return graph.errors
}

func (graph *Program) Exec(program *ast.Program, symbolTable st.SymbolTable) {
	for _, typeDecl := range program.TypeDecls {
		graph.TypeDeclarations[typeDecl.Id] = NewStructDecl(symbolTable.GetStruct(typeDecl.Id))
	}
	for _, varDecl := range program.VarDecls {
		for _, id := range varDecl.Ids {
			graph.VariableDeclarations[id] = NewGlobalVariable(symbolTable.GetVar(id), "0")
		}
	}
	for _, funcDecl := range program.FuncDecls {
		graph.FunctionDeclarations[funcDecl.Id] = NewFunctionDeclaration(funcDecl, symbolTable.GetFunc(funcDecl.Id),
			graph.LabelDeclarations)
	}
	graph.CFuncDeclarations[CMALLOC.funcName] = &CMALLOC
	graph.CFuncDeclarations[CFREE.funcName] = &CFREE
	graph.CFuncDeclarations[CPRINTF.funcName] = &CPRINTF
	graph.CFuncDeclarations[CSCANF.funcName] = &CSCANF
}

func (graph *Program) String() string {
	var sb strings.Builder
	sb.WriteString("// Code generated by llvm; DO NOT EDIT.\n\n")
	sb.WriteString(graph.SourceFilename + "\n")
	sb.WriteString(graph.TargetTriplet + "\n")
	for _, td := range graph.TypeDeclarations {
		sb.WriteString(td.LLVMDeclaration())
		sb.WriteString("\n")
	}
	for _, td := range graph.VariableDeclarations {
		sb.WriteString(td.LLVMDeclaration())
		sb.WriteString("\n")
	}
	for _, td := range graph.FunctionDeclarations {
		sb.WriteString(td.LLVMDeclaration())
		sb.WriteString("\n")
	}
	for _, td := range graph.LabelDeclarations {
		sb.WriteString(td.LLVMDeclaration())
		sb.WriteString("\n")
	}
	for _, td := range graph.CFuncDeclarations {
		sb.WriteString(td.LLVMDeclaration())
		sb.WriteString("\n")
	}
	return sb.String()
}
