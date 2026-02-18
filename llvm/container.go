package llvm

import (
	"fmt"
	"golite/ast"
	"golite/internal"
	"golite/st"
	"strings"
)

func ResolveInternalTypeInvocationName(name string, typeDecls map[string]*StructDecl) LLVMAccessor {
	obj, ok := typeDecls[name]
	if ok {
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

type StructRegister struct {
	field  string
	ty     LLVMAccessor
	offset int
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

func NewStructRegister(field string, ty LLVMAccessor, offset int) *StructRegister {
	return &StructRegister{field: field, ty: ty, offset: offset}
}
func (r *StructRegister) LLVMDeclaration() string { return r.field }
func (r *StructRegister) LLVMInvocation() string  { return r.field }
func (r *StructRegister) IsMemory()               {}
func (r *StructRegister) GetType() LLVMAccessor   { return r.ty }
func (r *StructRegister) CalculateOffset() int    { return r.offset }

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
	Types         []*StructRegister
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
var PTR = &BuiltInDecl{"prt"}
var NULLPTR = &Register{reg: "null", ty: PTR}

func (d *BuiltInDecl) LLVMDeclaration() string {
	return d.llvmName
}
func (d *BuiltInDecl) LLVMInvocation() string {
	return d.llvmName
}

func NewStructDecl(structEntry *st.StructEntry, typeDecl map[string]*StructDecl) *StructDecl {
	var fields map[string]*Register = ResolveTypesDeclLLVMFromSymbolTable(structEntry.Fields, typeDecl)
	var fieldShort []*StructRegister = make([]*StructRegister, 0)
	for _, value := range fields {
		fieldShort = append(fieldShort, NewStructRegister(value.reg, value.ty, 0))
	}
	var structDecl = &StructDecl{structEntry, fmt.Sprintf("%%struct.%s", structEntry.Name),
		fieldShort}
	for i := range structDecl.Types {
		structDecl.Types[i].offset = i
	}
	return structDecl
}
func (d *StructDecl) LLVMDeclaration() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("%s = type {", d.formattedName))
	for k, j := range d.Types {
		sb.WriteString(fmt.Sprintf("%s", j.GetType().LLVMInvocation()))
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
	return fmt.Sprintf("%s = common global %s %s", v.formattedName, v.ty.LLVMInvocation(), v.value)
}
func (v *GlobalVariable) LLVMInvocation() string {
	return v.formattedName
}
func (v *GlobalVariable) IsMemory()             {}
func (v *GlobalVariable) GetType() LLVMAccessor { return v.ty }
func NewGlobalVariable(variableEntry *st.VarEntry, value string, typeDecl map[string]*StructDecl) *GlobalVariable {
	return &GlobalVariable{variableEntry, fmt.Sprintf("@%s", variableEntry.Name),
		ResolveTypeDeclLLVMFromSt(variableEntry.Ty, typeDecl), value}
}

func ResolveTypeDeclLLVMFromSt(value internal.Type, typeDecl map[string]*StructDecl) LLVMAccessor {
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

func ResolveTypesDeclLLVMFromSymbolTable(i map[string]internal.Type, typeDecl map[string]*StructDecl) map[string]*Register {
	var resolved map[string]*Register = make(map[string]*Register)
	for key, value := range i {
		resolved[key] = NewRegister(key, ResolveTypeDeclLLVMFromSt(value, typeDecl))
	}
	return resolved
}

type FunctionDeclaration struct {
	retTy                LLVMAccessor
	funcName             string
	parameters           map[string]*Register
	variableDeclarations map[string]*Register
	block                Block

	returnAddress      *Register
	returnInstructions []Instruction

	program *Program
}

// DeferReturnStatement Should take the return value and twist the register to store the value, and recursive preserve
// the value until return
func (fd *FunctionDeclaration) DeferReturnStatement(returnValue Memory, nonTerminalBlock Block) {
	fd.returnInstructions = append(fd.returnInstructions, NewReturnInstruction(returnValue))
	//TODO:  Twiddle!
}
func (fd *FunctionDeclaration) LLVMDeclaration() string {
	var decl string
	var topoWalk map[string]string = make(map[string]string)
	decl += fmt.Sprintf("define %s @%s(", fd.retTy.LLVMInvocation(), fd.funcName)
	if fd.parameters != nil && len(fd.parameters) > 0 {
		for _, parameter := range fd.parameters {
			decl += fmt.Sprintf("%s %%%s, ", parameter.ty.LLVMInvocation(), parameter.LLVMInvocation())
		}
		decl = decl[:len(decl)-2]
	}
	if fd.block != nil {
		decl += ")\n{\n"

		var blocks []Block = append(make([]Block, 0), fd.block)
		for len(blocks) > 0 {
			block := blocks[0]
			blocks = blocks[1:]
			for _, child := range block.Children() {
				_, ok := topoWalk[child.GetLabel()]
				if !ok {
					topoWalk[child.GetLabel()] = child.GetLabel()
					blocks = append(blocks, child)
				}
			}
			decl += fd.program.LabelDeclarations[block.GetLabel()].LLVMDeclaration()
		}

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
	cstring, i := reformatCString(cstring)
	return &StringConstantDeclaration{cstring, i, name}
}
func reformatCString(cstring string) (string, int) {
	var init int = len(cstring)
	var delta int = 0
	var tmp int = 0
	cstring = strings.Replace(cstring, "\\n", "\\0A", -1)
	tmp = len(cstring)
	cstring = strings.Replace(cstring, "%d", "%ld", -1)
	delta += len(cstring) - tmp
	cstring += "\\00"
	return cstring, delta + init + 1
}
func (ld *StringConstantDeclaration) LLVMDeclaration() string {
	return fmt.Sprintf("%s = private unnamed_addr constant [%d x %s] c\"%s\", align 1",
		ld.name, ld.allignment, I8.LLVMInvocation(), ld.cstring)
}
func (ld *StringConstantDeclaration) LLVMInvocation() string {
	return ld.name
}
func (ld *StringConstantDeclaration) IsMemory() {}
func (ld *StringConstantDeclaration) GetType() LLVMAccessor {
	return I32
}

func NewFunctionDeclaration(astDecl *ast.FuncDecl, stDecl *st.FuncEntry,
	labelDecls map[string]*LabelDeclaration, program *Program) *FunctionDeclaration {
	var retTy LLVMAccessor
	if stDecl.ReturnType == nil || stDecl.ReturnType.String() == "void" {
		retTy = VOID
		if stDecl.Name == "main" {
			retTy = I64
		}
	} else {
		retTy = ResolveTypeDeclLLVMFromSt(stDecl.ReturnType, program.TypeDeclarations)
	}
	funcBlockDecl := NewBasicBlock(program.NextAvailableLabel())
	program.LabelDeclarations[funcBlockDecl.GetLabel()] = NewLabelDeclaration(funcBlockDecl)
	funcDecl := &FunctionDeclaration{retTy,
		stDecl.Name,
		ResolveTypesDeclLLVMFromSymbolTable(stDecl.Params, program.TypeDeclarations),
		ResolveFunctionVariableDeclarations(astDecl, program),
		funcBlockDecl,
		NewRegister("%__ret_val", retTy),
		make([]Instruction, 0),
		program}
	funcDecl.block.AddInstruction(NewAllocaInstruction(funcDecl.returnAddress))
	var replace = make(map[string]*Register)
	for _, paramater := range funcDecl.parameters {
		var sourceReg Memory = NewRegister(
			fmt.Sprintf("%%%s", paramater.LLVMInvocation()),
			paramater.GetType())
		var destReg *Register = NewRegister(
			fmt.Sprintf("%%_P__%s", paramater.LLVMInvocation()),
			paramater.GetType())
		replace[paramater.LLVMInvocation()] = destReg
		funcDecl.block.AddInstruction(NewAllocaInstruction(destReg))
		funcDecl.block.AddInstruction(NewStoreInstruction(destReg, sourceReg))
	}
	for key, value := range replace {
		funcDecl.parameters[key] = value
	}
	for _, register := range funcDecl.variableDeclarations {
		funcDecl.block.AddInstruction(NewAllocaInstruction(register))
	}

	//Block should now refer to func exit pt.
	block := ProcessAstStatements(astDecl.Stmts, funcDecl.block, labelDecls, program, funcDecl)

	var retReg = NewRegister(program.NextAvailableRegister(), funcDecl.returnAddress.GetType())
	block.AddInstruction(NewStoreInstruction(retReg, funcDecl.returnAddress))
	block.AddInstruction(NewReturnInstruction(retReg))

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

func ProcessAstStatements(statements []ast.Statement, block Block, labelDecls map[string]*LabelDeclaration, program *Program, funcName *FunctionDeclaration) Block {
	var currentBlock Block = block
	for _, stmt := range statements {
		switch stmt := stmt.(type) {
		case *ast.LoopStmt:
			loop := NewBasicBlock(program.NextAvailableLabel())
			labelDecls[loop.GetLabel()] = NewLabelDeclaration(loop)
			ProcessAstStatements(stmt.Body, loop, labelDecls, program, funcName)

			currentBlock.AddLoop(stmt, loop, program, funcName)
		default:
			currentBlock = currentBlock.AddStatement(stmt, program, funcName)
		}
	}
	return currentBlock
}

var CMALLOC FunctionDeclaration = FunctionDeclaration{I8Star, "malloc",
	map[string]*Register{I32.LLVMInvocation(): {reg: "", ty: I32}},
	nil,
	nil,
	NewRegister("%__ret_val", I8Star),
	make([]Instruction, 0),
	nil}
var CFREE FunctionDeclaration = FunctionDeclaration{VOID,
	"free",
	map[string]*Register{I8Star.LLVMInvocation(): {reg: "", ty: I8Star}},
	nil,
	nil,
	NewRegister("%__ret_val", VOID),
	make([]Instruction, 0),
	nil}
var CPRINTF FunctionDeclaration = FunctionDeclaration{I32,
	"printf",
	map[string]*Register{I8Star.LLVMInvocation(): {reg: "", ty: I8Star}, "...": {reg: "", ty: I8Star}},
	nil,
	nil,
	NewRegister("%__ret_val", I32),
	make([]Instruction, 0),
	nil}
var CSCANF FunctionDeclaration = FunctionDeclaration{I32,
	"scanf",
	map[string]*Register{I8Star.LLVMInvocation(): {reg: "", ty: I8Star}, "...": {reg: "", ty: I8Star}},
	nil,
	nil,
	NewRegister("%__ret_val", I32),
	make([]Instruction, 0),
	nil}
