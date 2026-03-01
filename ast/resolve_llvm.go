package ast

import (
	"golite/internal"
	"golite/llvm"
	"golite/st"
)

type LLVMProvider interface {
	ResolveLLVM(st st.SymbolTable, p *llvm.Module)
}

// ------------ program ------------

func (n *Program) ResolveLLVM(st st.SymbolTable, p *llvm.Module) {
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

func (n *TypeDef) ResolveLLVM(st st.SymbolTable, p *llvm.Module) {
	entry, _ := st.GetStruct(n.id)

	ty := p.GetStructType(n.id)
	fieldTypes := make([]llvm.Type, len(n.fields))
	for i, id := range entry.GetFields() {
		ty, _ := entry.GetField(id)
		fieldTypes[i] = ty.ToLLVMType(p)
	}
	ty.SetFields(fieldTypes)
}

func (n *VarDecl) ResolveLLVM(st st.SymbolTable, p *llvm.Module) {
	for _, id := range n.ids {
		entry, _ := st.GetVar(id)
		ty := entry.GetType().ToLLVMType(p)
		p.AddGlobalVar(id, ty)
	}
}

func (n *FuncDef) ResolveLLVM(st st.SymbolTable, p *llvm.Module) {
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
		alloca := llvm.NewAllocaInstr(ty)
		b.AddInstr(llvm.NewAssignInstr(v, alloca))
		b.AddInstr(llvm.NewStoreInstr(reg, v))
	}

	localTable := entry.GetLocalTable()
	for _, decl := range n.varDecls {
		for _, id := range decl.ids {
			entry, _ := localTable.GetVar(id)
			ty := entry.GetType().ToLLVMType(p)
			v := fn.AddLocalVar(id, ty)
			alloca := llvm.NewAllocaInstr(ty)
			b.AddInstr(llvm.NewAssignInstr(v, alloca))
		}
	}

	for _, stmt := range n.stmts {
		b = stmt.ResolveLLVM(st, p, fn, b)
	}

	if n.id == "main" {
		b.AddInstr(llvm.NewRetInstr(llvm.I64_ZERO))
	} else {
		defaultVal := retTy.Default()
		b.AddInstr(llvm.NewRetInstr(defaultVal))
	}
}

// ------------ statements ------------

func (n *AssignStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	lval := n.lval.ResolveLVal(st, p, fn, b)
	rval := n.rval.ResolveRVal(st, p, fn, b)
	b.AddInstr(llvm.NewStoreInstr(rval, lval))
	return b
}

func (n *PrintStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	fmtStr := p.AddStaticStr(n.fmtStr)

	fmtStrReg := fn.NewRegister(llvm.NewPtrType(llvm.I8))
	getelementptr := llvm.NewGetElementPtrInstr(fmtStr, 0)
	b.AddInstr(llvm.NewAssignInstr(fmtStrReg, getelementptr))

	exprs := make([]*llvm.Value, len(n.exprs)+1)
	exprs[0] = fmtStrReg
	for i, expr := range n.exprs {
		exprs[i+1] = expr.ResolveRVal(st, p, fn, b)
	}
	b.AddInstr(llvm.NewCallInstr(llvm.CPRINTF, exprs))
	return b
}

func (n *ReadStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	// scan into global variable
	getelementptr := llvm.NewGetElementPtrInstr(p.ScanFmtStr, 0)
	fmtStrReg := fn.NewRegister(llvm.NewPtrType(llvm.I8))
	b.AddInstr(llvm.NewAssignInstr(fmtStrReg, getelementptr))

	// load global variable into register
	b.AddInstr(llvm.NewCallInstr(llvm.CSCANF, []*llvm.Value{fmtStrReg, p.ScanAddr}))
	load := llvm.NewLoadInstr(p.ScanAddr)
	scanReg := fn.NewRegister(llvm.I64)
	b.AddInstr(llvm.NewAssignInstr(scanReg, load))

	// restore register into lvalue
	lval := n.lval.ResolveLVal(st, p, fn, b)
	b.AddInstr(llvm.NewStoreInstr(scanReg, lval))

	return b
}

func (n *DeleteStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	expr := n.expr.ResolveRVal(st, p, fn, b)

	b.AddInstr(llvm.NewCallInstr(llvm.CFREE, []*llvm.Value{expr}))
	return b
}

func (n *CondStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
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

func (n *LoopStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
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

func (n *ReturnStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	if n.expr == nil {
		b.AddInstr(llvm.NewRetInstr(llvm.VOID_VAL))
	} else {
		val := n.expr.ResolveRVal(st, p, fn, b)
		b.AddInstr(llvm.NewRetInstr(val))
	}
	return b
}

func (n *InvocStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	n.expr.ResolveRVal(st, p, fn, b)
	return b
}

// ------------ expressions ------------

func (n *InvocExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	called := p.GetFunc(n.fn)
	reg := fn.NewRegister(called.GetReturnType())
	args := make([]*llvm.Value, len(n.args))
	for i, arg := range n.args {
		args[i] = arg.ResolveRVal(st, p, fn, b)
	}
	call := llvm.NewCallInstr(called, args)
	b.AddInstr(llvm.NewAssignInstr(reg, call))
	return reg
}

func (n *FieldExpr) ResolveLVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	expr := n.expr.ResolveRVal(st, p, fn, b)
	exprTyId := expr.Type().(*llvm.Ptr).Deref().(*llvm.StructType).GetId()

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
	getelementptr := llvm.NewGetElementPtrInstr(expr, offset)
	b.AddInstr(llvm.NewAssignInstr(reg, getelementptr))

	return reg
}

func (n *FieldExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	ptr := n.ResolveLVal(st, p, fn, b)
	reg := fn.NewRegister(n.GetType().ToLLVMType(p))
	load := llvm.NewLoadInstr(ptr)
	b.AddInstr(llvm.NewAssignInstr(reg, load))

	return reg
}

func (n *NewptrExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	regI8Ptr := fn.NewRegister(llvm.NewPtrType(llvm.I8))
	ty := p.GetStructType(n.id)
	byteSize := llvm.I32.Const(ty.ByteSize())
	malloc := llvm.NewCallInstr(llvm.CMALLOC, []*llvm.Value{byteSize})
	b.AddInstr(llvm.NewAssignInstr(regI8Ptr, malloc))

	ptrTy := llvm.NewPtrType(ty)
	reg := fn.NewRegister(ptrTy)
	bitcast := llvm.NewBitcastInstr(regI8Ptr, ptrTy)
	b.AddInstr(llvm.NewAssignInstr(reg, bitcast))
	return reg
}

func (n *VarExpr) ResolveLVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	return fn.GetVar(n.id, p)
}

func (n *VarExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	ptr := n.ResolveLVal(st, p, fn, b)
	reg := fn.NewRegister(n.GetType().ToLLVMType(p))
	load := llvm.NewLoadInstr(ptr)
	b.AddInstr(llvm.NewAssignInstr(reg, load))

	return reg
}

func (n *BinaryExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	lhs := n.lhs.ResolveRVal(st, p, fn, b)
	rhs := n.rhs.ResolveRVal(st, p, fn, b)

	reg := fn.NewRegister(n.GetType().ToLLVMType(p))
	var instr llvm.Instruction
	if op, icmp := internal.BinOpLLVM(n.op); icmp {
		instr = llvm.NewIcmpInstr(op, lhs, rhs)
	} else {
		instr = llvm.NewBinOpInstr(op, lhs, rhs)
	}
	b.AddInstr(llvm.NewAssignInstr(reg, instr))
	return reg
}

func (n *UnaryExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	expr := n.expr.ResolveRVal(st, p, fn, b)
	reg := fn.NewRegister(n.GetType().ToLLVMType(p))

	var instr llvm.Instruction
	switch n.op {
	case internal.NEG:
		instr = (llvm.NewBinOpInstr("sub", llvm.I64_ZERO, expr))
	case internal.NOT:
		instr = llvm.NewBinOpInstr("xor", expr, llvm.TRUE)
	default:
		panic("unreachable")
	}
	b.AddInstr(llvm.NewAssignInstr(reg, instr))
	return reg
}

// ------------ literal ------------

func (n *IntLit) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	return llvm.I64.Const(n.val)
}

func (n *BoolLit) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	if n.val {
		return llvm.TRUE
	} else {
		return llvm.FALSE
	}
}

func (n *NilLit) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) *llvm.Value {
	return n.GetType().ToLLVMType(p).(*llvm.Ptr).Null()
}
