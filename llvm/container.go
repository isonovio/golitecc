package llvm

import (
	"fmt"
	"golite/ast"
	"golite/internal"
	"golite/st"
	"strings"
)

func ResolveInternalTypeInvocationName(name string, typeDecls map[string]LLVMAccessor) LLVMAccessor {
	obj, ok := typeDecls[name]
	if !ok {
		return obj
	}
	panic("")
}

type LLVMAccessor interface {
	LLVMDeclaration() string //What you call to write type
	LLVMInvocation() string  //What you call to write type
}

type Memory interface {
	IsMemory()
	LLVMDeclaration() string //What you call to write type
	LLVMInvocation() string  //What you call to write type
	GetType() LLVMAccessor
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
func (r *Register) LLVMDeclaration() string { return r.reg }
func (r *Register) LLVMInvocation() string  { return r.reg }
func (r *Register) IsMemory()               {}
func (r *Register) GetType() LLVMAccessor   { return r.ty }

func NewLiteral(literal string, ty LLVMAccessor) *Literal {
	return &Literal{lit: literal, ty: ty}
}
func (r *Literal) LLVMDeclaration() string { return r.lit }
func (r *Literal) LLVMInvocation() string  { return r.lit }
func (r *Literal) IsMemory()               {}
func (r *Literal) GetType() LLVMAccessor   { return r.ty }

type StructDecl struct {
	StructEntry   *st.StructEntry
	formattedName string
	Types         []LLVMAccessor
}

type BuiltInDecl struct {
	llvmName string
}

var I64 = &BuiltInDecl{"i64"}
var I32 = &BuiltInDecl{"i32"}
var I16 = &BuiltInDecl{"i16"}
var I8 = &BuiltInDecl{"i8"}
var I8Star = &BuiltInDecl{"i8*"}
var I1 = &BuiltInDecl{"i1"}
var VOID = &BuiltInDecl{"void"}
var NULL = &BuiltInDecl{"NULL"}

func (d *BuiltInDecl) LLVMDeclaration() string {
	return d.llvmName
}
func (d *BuiltInDecl) LLVMInvocation() string {
	return d.llvmName
}

func NewStructDecl(structEntry *st.StructEntry, typeDecl map[string]LLVMAccessor) *StructDecl {
	return &StructDecl{structEntry, fmt.Sprintf("%%struct.%s", structEntry.Name),
		ResolveTypesDeclLLVMFromSt(structEntry.Fields, typeDecl)}
}
func (d *StructDecl) LLVMDeclaration() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("%s = type {", d.formattedName))
	for k, j := range d.Types {
		sb.WriteString(fmt.Sprintf("%s", j.LLVMInvocation()))
		if k < len(d.Types)-1 {
			sb.WriteString(", ")
		}
	}
	sb.WriteString("}")
	return sb.String()
}
func (d *StructDecl) LLVMInvocation() string {
	return fmt.Sprintf("%s*", d.formattedName)
}

type GlobalVariable struct {
	variableEntry *st.VarEntry
	formattedName string
	ty            LLVMAccessor
	value         string
}

func (v *GlobalVariable) LLVMDeclaration() string {
	return fmt.Sprintf("%s = common global %s %s", v.formattedName, v.ty, v.value)
}
func (v *GlobalVariable) LLVMInvocation() string {
	return v.formattedName
}
func (v *GlobalVariable) IsMemory()             {}
func (v *GlobalVariable) GetType() LLVMAccessor { return v.ty }
func NewGlobalVariable(variableEntry *st.VarEntry, value string, typeDecl map[string]LLVMAccessor) *GlobalVariable {
	return &GlobalVariable{variableEntry, fmt.Sprintf("@%s", variableEntry.Name),
		ResolveTypeDeclLLVMFromSt(variableEntry.Ty, typeDecl), value}
}

func ResolveTypeDeclLLVMFromSt(value internal.Type, typeDecl map[string]LLVMAccessor) LLVMAccessor {
	switch value.String() {
	case internal.BOOL.String():
		return I64
	case internal.INT.String():
		return I64
	case "":
		return VOID
	case "VOID":
		return VOID
	default:
		return ResolveInternalTypeInvocationName(value.String()[1:], typeDecl)
	}
}

func ResolveTypesDeclLLVMFromSt(i map[string]internal.Type, typeDecl map[string]LLVMAccessor) []LLVMAccessor {
	var resolved []LLVMAccessor
	for _, value := range i {
		resolved = append(resolved, ResolveTypeDeclLLVMFromSt(value, typeDecl))
	}
	return resolved
}

type FunctionDeclaration struct {
	retTy                LLVMAccessor
	funcName             string
	parameters           []LLVMAccessor
	variableDeclarations map[string]*Register
	block                Block
}

func (fd *FunctionDeclaration) LLVMDeclaration() string {
	var decl string
	decl += fmt.Sprintf("define %s @%s(", fd.retTy.LLVMInvocation(), fd.funcName)
	if fd.parameters != nil && len(fd.parameters) > 0 {
		for _, parameter := range fd.parameters {
			decl += fmt.Sprintf("%s, ", parameter.LLVMInvocation())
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

type StringConstantDeclaration struct {
	cstring    string
	allignment int
	name       string
}

func NewStringConstantDeclaration(cstring string, name string) *StringConstantDeclaration {
	return &StringConstantDeclaration{reformatCString(cstring), len(cstring), name}
}
func reformatCString(cstring string) string {
	cstring = strings.Replace(cstring, "\n", "\\0A", -1)
	cstring = strings.Replace(cstring, "%d", "%ld", -1)
	cstring += "\\00"
	return cstring
}
func (ld *StringConstantDeclaration) LLVMDeclaration() string {
	return fmt.Sprintf("@.%s = private unnamed_addr constant [%d x %s] c\"%s\", align 1",
		ld.name, ld.allignment, I8.LLVMInvocation(), ld.cstring)
}
func (ld *StringConstantDeclaration) LLVMInvocation() string {
	return fmt.Sprintf("@.%s", ld.cstring)
}
func (ld *StringConstantDeclaration) IsMemory() {}

func NewFunctionDeclaration(astDecl *ast.FuncDecl, stDecl *st.FuncEntry,
	labelDecls map[string]*LabelDeclaration, program *Program) *FunctionDeclaration {
	var retTy LLVMAccessor
	if stDecl.ReturnType == nil || stDecl.ReturnType.String() == "void" {
		retTy = VOID
	} else {
		retTy = ResolveTypeDeclLLVMFromSt(stDecl.ReturnType, program.TypeDeclarations)
	}
	funcDecl := &FunctionDeclaration{retTy,
		stDecl.Name,
		ResolveTypesDeclLLVMFromSt(stDecl.Params, program.TypeDeclarations),
		ResolveFunctionVariableDeclarations(astDecl, program),
		NewBasicBlock(stDecl.Name)}
	for _, register := range funcDecl.variableDeclarations {
		funcDecl.block.AddInstruction(register)
	}
	ProcessAstStatements(astDecl.Stmts, funcDecl.block, labelDecls, program, funcDecl)
	return funcDecl
}

func ResolveFunctionVariableDeclarations(funcDecl *ast.FuncDecl, program *Program) map[string]*Register {
	functionVars := make(map[string]*Register)
	for _, decl := range funcDecl.VarDecls {
		for _, id := range decl.Ids {
			functionVars[id] = &Register{
				reg: "%" + id,
				ty: ResolveTypeDeclLLVMFromSt(program.symbolTable.GetFunc(funcDecl.Id).LocalTable.GetVar(id).Ty,
					program.TypeDeclarations),
			}
		}
	}
	return functionVars
}

func ProcessAstStatements(statements []ast.Statement, block Block, labelDecls map[string]*LabelDeclaration, program *Program, funcName *FunctionDeclaration) {
	for _, stmt := range statements {
		switch stmt := stmt.(type) {
		case *ast.CondStmt:
			//Create Then/Else
			then := NewBasicBlock(program.NextAvailableLabel())
			otherwise := NewBasicBlock(program.NextAvailableLabel())

			//Register these blocks with the printer - May be redundent
			labelDecls[then.GetLabel()] = NewLabelDeclaration(then)
			labelDecls[otherwise.GetLabel()] = NewLabelDeclaration(otherwise)

			//Recursively Build on Then/Else
			ProcessAstStatements(stmt.Then, then, labelDecls, program, funcName)
			ProcessAstStatements(stmt.Else, otherwise, labelDecls, program, funcName)

			//Add build branches to control block as child.
			block.AddBranch(stmt, then, otherwise, program, funcName)
		case *ast.LoopStmt:
			loop := NewBasicBlock(program.NextAvailableLabel())
			labelDecls[loop.GetLabel()] = NewLabelDeclaration(loop)
			ProcessAstStatements(stmt.Body, loop, labelDecls, program, funcName)

			block.AddLoop(stmt, loop, program, funcName)
		default:
			block.AddStatement(stmt, program, funcName)
		}
	}
}

var CMALLOC FunctionDeclaration = FunctionDeclaration{I8Star, "malloc",
	append(make([]LLVMAccessor, 0), I32),
	nil,
	nil}
var CFREE FunctionDeclaration = FunctionDeclaration{VOID, "free",
	append(make([]LLVMAccessor, 0), I8Star), nil, nil}
var CPRINTF FunctionDeclaration = FunctionDeclaration{I32, "printf",
	append(make([]LLVMAccessor, 0), I8Star, &Literal{
		lit: "...",
		ty:  nil,
	}), nil, nil}
var CSCANF FunctionDeclaration = FunctionDeclaration{I32, "scanf",
	append(make([]LLVMAccessor, 0), I8Star, &Literal{
		lit: "...",
		ty:  nil,
	}), nil, nil}
