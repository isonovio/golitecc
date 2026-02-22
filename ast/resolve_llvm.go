package ast

import (
	"golite/internal"
	"golite/llvm"
	"golite/st"
	"strconv"
)

type LLVMProvider interface {
	ResolveLLVM(st st.SymbolTable, p *llvm.Program)
}

// ------------ program ------------

func (n *Program) ResolveLLVM(st st.SymbolTable, p *llvm.Program) {
	for _, decl := range n.typeDefs {
		decl.ResolveLLVM(st, p)
	}
	for _, decl := range n.varDecls {
		decl.ResolveLLVM(st, p)
	}
	for _, decl := range n.funcDefs {
		decl.ResolveLLVM(st, p)
	}
}

// ------------ declarations ------------

func (n *TypeDef) ResolveLLVM(st st.SymbolTable, p *llvm.Program) {
	entry, _ := st.GetStruct(n.id)

	ty := p.GetStructType(n.id)
	fieldTypes := make([]llvm.Type, len(n.fields))
	for i, id := range entry.GetFields() {
		ty, _ := entry.GetField(id)
		fieldTypes[i] = ty.ToLLVMType(p)
	}
	ty.SetFields(fieldTypes)
}

func (n *VarDecl) ResolveLLVM(st st.SymbolTable, p *llvm.Program) {
	for _, id := range n.ids {
		entry, _ := st.GetVar(id)
		ty := entry.GetType().ToLLVMType(p)
		p.AddGlobalVar(id, ty)
	}
}

func (n *FuncDef) ResolveLLVM(st st.SymbolTable, p *llvm.Program) {
	entry, _ := st.GetFunc(n.id)
	var retTy llvm.Type
	if n.id == "main" {
		retTy = llvm.I64
	} else {
		retTy = entry.GetRetType().ToLLVMType(p)
	}

	fn := p.AddInterFunc(n.id, retTy)
	b := fn.NewBlock(make([]*llvm.Block, 0))

	for _, arg := range n.args {
		ty := entry.GetArgType(arg.id).ToLLVMType(p)
		reg, v := fn.AddParam(arg.id, ty)
		b.AddInstr(llvm.NewAllocaInstr(v, ty))
		b.AddInstr(llvm.NewStoreInstr(reg, v))
	}

	localTable := entry.GetLocalTable()
	for _, decl := range n.varDecls {
		for _, id := range decl.ids {
			entry, _ := localTable.GetVar(id)
			ty := entry.GetType().ToLLVMType(p)
			v := fn.AddLocalVar(id, ty)
			b.AddInstr(llvm.NewAllocaInstr(v, ty))
		}
	}

	for _, stmt := range n.stmts {
		b = stmt.ResolveLLVM(st, p, fn, b)
	}

	if n.id == "main" {
		zero := llvm.NewLiteral(llvm.I64, "0")
		b.AddInstr(llvm.NewRetValInstr(zero))
	} else if retTy == llvm.VOID {
		b.AddInstr(llvm.NewRetVoidInstr())
	} else {
		defaultVal := retTy.Default()
		b.AddInstr(llvm.NewRetValInstr(defaultVal))
	}
}

// ------------ statements ------------

func (n *AssignStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	lval := n.lval.ResolveLVal(st, p, fn, b)
	rval := n.rval.ResolveRVal(st, p, fn, b)
	b.AddInstr(llvm.NewStoreInstr(rval, lval))
	return b
}

func (n *PrintStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	fmtStr := p.AddStaticStr(n.fmtStr)
	fmtStrReg := fn.NewRegister(llvm.NewPtrType(llvm.I8))
	b.AddInstr(llvm.NewLoadStaticStr(fmtStrReg, fmtStr))

	exprs := make([]llvm.Accessor, len(n.exprs)+1)
	exprs[0] = fmtStrReg
	for i, expr := range n.exprs {
		exprs[i+1] = expr.ResolveRVal(st, p, fn, b)
	}
	reg := fn.NewRegister(llvm.CPRINTF.GetReturnType())
	b.AddInstr(llvm.NewCallInstr(reg, llvm.CPRINTF, exprs))
	return b
}

func (n *ReadStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	fmtStrReg := fn.NewRegister(llvm.NewPtrType(llvm.I8))
	b.AddInstr(llvm.NewLoadStaticStr(fmtStrReg, p.ScanFmtStr))

	lval := n.lval.ResolveLVal(st, p, fn, b)

	reg := fn.NewRegister(llvm.CSCANF.GetReturnType())
	b.AddInstr(llvm.NewCallInstr(reg, llvm.CSCANF, []llvm.Accessor{fmtStrReg, lval}))
	return b
}

func (n *DeleteStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	expr := n.expr.ResolveRVal(st, p, fn, b)

	reg := fn.NewRegister(llvm.CFREE.GetReturnType())
	b.AddInstr(llvm.NewCallInstr(reg, llvm.CFREE, []llvm.Accessor{expr}))
	return b
}

func (n *CondStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	thenBlock := fn.NewBlock([]*llvm.Block{b})
	b.AddChild(thenBlock)
	elseBlock := fn.NewBlock([]*llvm.Block{b})
	b.AddChild(elseBlock)
	cond := n.cond.ResolveRVal(st, p, fn, b)
	b.AddInstr(llvm.NewBr2Instr(cond, thenBlock, elseBlock))

	for _, stmt := range n.brThen {
		thenBlock = stmt.ResolveLLVM(st, p, fn, thenBlock)
	}
	for _, stmt := range n.brElse {
		elseBlock = stmt.ResolveLLVM(st, p, fn, elseBlock)
	}

	nextBlock := fn.NewBlock([]*llvm.Block{thenBlock, elseBlock})
	thenBlock.AddChild(nextBlock)
	thenBlock.AddInstr(llvm.NewBr1Instr(nextBlock))
	elseBlock.AddChild(nextBlock)
	elseBlock.AddInstr(llvm.NewBr1Instr(nextBlock))

	return nextBlock
}

func (n *LoopStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	entryBlock := fn.NewBlock([]*llvm.Block{b})
	b.AddChild(entryBlock)
	b.AddInstr(llvm.NewBr1Instr(entryBlock))

	loopBlock := fn.NewBlock([]*llvm.Block{entryBlock})
	entryBlock.AddChild(loopBlock)
	exitBlock := fn.NewBlock([]*llvm.Block{entryBlock})
	entryBlock.AddChild(exitBlock)
	cond := n.cond.ResolveRVal(st, p, fn, entryBlock)
	entryBlock.AddInstr(llvm.NewBr2Instr(cond, loopBlock, exitBlock))

	for _, stmt := range n.body {
		loopBlock = stmt.ResolveLLVM(st, p, fn, loopBlock)
	}

	loopBlock.AddChild(entryBlock)
	loopBlock.AddInstr(llvm.NewBr1Instr(entryBlock))

	return exitBlock
}

func (n *ReturnStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	if n.expr == nil {
		b.AddInstr(llvm.NewRetVoidInstr())
	} else {
		val := n.expr.ResolveRVal(st, p, fn, b)
		b.AddInstr(llvm.NewRetValInstr(val))
	}
	return b
}

func (n *InvocStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	n.expr.ResolveRVal(st, p, fn, b)
	return b
}

// ------------ expressions ------------

func (n *InvocExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	called := p.GetFunc(n.fn)
	reg := fn.NewRegister(called.GetReturnType())
	args := make([]llvm.Accessor, len(n.args))
	for i, arg := range n.args {
		args[i] = arg.ResolveRVal(st, p, fn, b)
	}
	b.AddInstr(llvm.NewCallInstr(reg, called, args))
	return reg
}

func (n *FieldExpr) ResolveLVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	expr := n.expr.ResolveRVal(st, p, fn, b)
	exprTyId := expr.GetType().(*llvm.Ptr).Deref().(*llvm.StructType).GetId()

	offset := -1
	entry, _ := st.GetStruct(exprTyId)
	for i, param := range entry.GetFields() {
		if param == n.field {
			offset = i
			break
		}
	}
	if offset == -1 {
		panic("field not found")
	}

	reg := fn.NewRegister(llvm.NewPtrType(n.GetType().ToLLVMType(p)))
	b.AddInstr(llvm.NewFieldAccessInstr(reg, expr, offset))

	return reg
}

func (n *FieldExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	ptr := n.ResolveLVal(st, p, fn, b)
	reg := fn.NewRegister(n.GetType().ToLLVMType(p))
	b.AddInstr(llvm.NewLoadInstr(reg, ptr))

	return reg
}

func (n *NewptrExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	regI8Ptr := fn.NewRegister(llvm.NewPtrType(llvm.I8))
	ty := p.GetStructType(n.id)
	literal := llvm.NewLiteral(llvm.I32, strconv.Itoa(ty.ByteSize()))
	b.AddInstr(llvm.NewCallInstr(regI8Ptr, llvm.CMALLOC, []llvm.Accessor{literal}))

	reg := fn.NewRegister(llvm.NewPtrType(ty))
	b.AddInstr(llvm.NewBitcastInstr(reg, regI8Ptr))
	return reg
}

func (n *VarExpr) ResolveLVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	return fn.GetVar(n.id, p)
}

func (n *VarExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	ptr := n.ResolveLVal(st, p, fn, b)
	reg := fn.NewRegister(n.GetType().ToLLVMType(p))
	b.AddInstr(llvm.NewLoadInstr(reg, ptr))

	return reg
}

func (n *BinaryExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	lhs := n.lhs.ResolveRVal(st, p, fn, b)
	rhs := n.rhs.ResolveRVal(st, p, fn, b)

	var reg *llvm.Register
	if op, icmp := internal.BinOpLLVM(n.op); icmp {
		reg = fn.NewRegister(llvm.I1)
		b.AddInstr(llvm.NewIcmpInstr(reg, op, lhs, rhs))

	} else {
		reg = fn.NewRegister(n.GetType().ToLLVMType(p))
		b.AddInstr(llvm.NewBinOpInstr(reg, op, lhs, rhs))
	}
	return reg
}

func (n *UnaryExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	expr := n.expr.ResolveRVal(st, p, fn, b)
	reg := fn.NewRegister(n.GetType().ToLLVMType(p))

	switch n.op {
	case internal.NEG:
		zero := llvm.NewLiteral(llvm.I64, "0")
		b.AddInstr(llvm.NewBinOpInstr(reg, "sub", zero, expr))
	case internal.NOT:
		one := llvm.NewLiteral(llvm.I1, "1")
		b.AddInstr(llvm.NewBinOpInstr(reg, "xor", expr, one))
	default:
		panic("unreachable")
	}
	return reg
}

// ------------ literal ------------

func (n *IntLit) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	return llvm.NewLiteral(llvm.I64, strconv.Itoa(n.val))
}

func (n *BoolLit) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	if n.val {
		return llvm.NewLiteral(llvm.I1, "1")
	} else {
		return llvm.NewLiteral(llvm.I1, "0")
	}
}

func (n *NilLit) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	return llvm.NewLiteral(llvm.NewPtrType(llvm.I8), "null")
}
