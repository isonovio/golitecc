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
	for _, def := range n.typeDefs {
		def.ResolveLLVM(st, p)
	}
	for _, decl := range n.varDecls {
		decl.ResolveLLVM(st, p)
	}
	for _, def := range n.funcDefs {
		def.ResolveLLVMDeclare(st, p)
	}
	for _, def := range n.funcDefs {
		def.ResolveLLVMDefine(st, p)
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

func (n *FuncDef) ResolveLLVMDeclare(st st.SymbolTable, p *llvm.Module) {
	entry, _ := st.GetFunc(n.id)
	var retTy llvm.Type
	if n.id == "main" {
		retTy = llvm.I64
	} else {
		retTy = entry.GetRetType().ToLLVMType(p)
	}

	fn := p.AddInternFunc(n.id, retTy)
	b := fn.GetEntryBlock()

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

}

func (n *FuncDef) ResolveLLVMDefine(st st.SymbolTable, p *llvm.Module) {
	fn := p.GetFunc(n.id).(*llvm.InternFunc)
	b := fn.GetEntryBlock()

	returns := false
	for _, stmt := range n.stmts {
		b, returns = stmt.ResolveLLVM(st, p, fn, b)
		if returns {
			break
		}
	}

	if !returns {
		if n.id == "main" {
			b.SetTerminator(llvm.NewRetInstr(llvm.I64_ZERO))
		} else {
			defaultVal := fn.GetReturnType().Default()
			b.SetTerminator(llvm.NewRetInstr(defaultVal))
		}
	}
}

// ------------ statements ------------

func (n *AssignStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) (*llvm.Block, bool) {
	lval := n.lval.ResolveLVal(st, p, fn, b)
	rval := n.rval.ResolveRVal(st, p, fn, b)
	b.AddInstr(llvm.NewStoreInstr(rval, lval))
	return b, false
}

func (n *PrintStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) (*llvm.Block, bool) {
	fmtStr := p.AddStaticStr(n.fmtStr)

	fmtStrReg := fn.NewRegister(llvm.PTR)
	getelementptr := llvm.NewGetElementPtrInstr(fmtStr, 0)
	b.AddInstr(llvm.NewAssignInstr(fmtStrReg, getelementptr))

	exprs := make([]llvm.Value, len(n.exprs)+1)
	exprs[0] = fmtStrReg
	for i, expr := range n.exprs {
		exprs[i+1] = expr.ResolveRVal(st, p, fn, b)
	}
	b.AddInstr(llvm.NewCallInstr(llvm.CPRINTF, exprs))
	return b, false
}

func (n *ReadStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) (*llvm.Block, bool) {
	// scan into global variable
	getelementptr := llvm.NewGetElementPtrInstr(p.ScanFmtStr, 0)
	fmtStrReg := fn.NewRegister(llvm.PTR)
	b.AddInstr(llvm.NewAssignInstr(fmtStrReg, getelementptr))

	// load global variable into register
	b.AddInstr(llvm.NewCallInstr(llvm.CSCANF, []llvm.Value{fmtStrReg, p.ScanAddr}))
	load := llvm.NewLoadInstr(p.ScanAddr)
	scanReg := fn.NewRegister(llvm.I64)
	b.AddInstr(llvm.NewAssignInstr(scanReg, load))

	// restore register into lvalue
	lval := n.lval.ResolveLVal(st, p, fn, b)
	b.AddInstr(llvm.NewStoreInstr(scanReg, lval))

	return b, false
}

func (n *DeleteStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) (*llvm.Block, bool) {
	expr := n.expr.ResolveRVal(st, p, fn, b)

	bitcast := llvm.NewBitcastInstr(expr, llvm.PTR)
	reg := fn.NewRegister(llvm.PTR)
	b.AddInstr(llvm.NewAssignInstr(reg, bitcast))

	b.AddInstr(llvm.NewCallInstr(llvm.CFREE, []llvm.Value{reg}))
	return b, false
}

func (n *CondStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) (*llvm.Block, bool) {
	thenBlock := fn.NewBlock()
	b.AddChild(thenBlock)
	elseBlock := fn.NewBlock()
	b.AddChild(elseBlock)
	cond := n.cond.ResolveRVal(st, p, fn, b)
	b.SetTerminator(llvm.NewBr2Instr(cond, thenBlock, elseBlock))

	thenReturns := false
	for _, stmt := range n.brThen {
		thenBlock, thenReturns = stmt.ResolveLLVM(st, p, fn, thenBlock)
		if thenReturns {
			break
		}
	}
	elseReturns := false
	for _, stmt := range n.brElse {
		elseBlock, elseReturns = stmt.ResolveLLVM(st, p, fn, elseBlock)
		if elseReturns {
			break
		}
	}

	if thenReturns && elseReturns {
		return nil, true
	} else if thenReturns {
		nextBlock := fn.NewBlock()
		elseBlock.AddChild(nextBlock)
		elseBlock.SetTerminator(llvm.NewBr1Instr(nextBlock))
		return nextBlock, false
	} else if elseReturns {
		nextBlock := fn.NewBlock()
		thenBlock.AddChild(nextBlock)
		thenBlock.SetTerminator(llvm.NewBr1Instr(nextBlock))
		return nextBlock, false
	} else {
		nextBlock := fn.NewBlock()
		thenBlock.AddChild(nextBlock)
		thenBlock.SetTerminator(llvm.NewBr1Instr(nextBlock))
		elseBlock.AddChild(nextBlock)
		elseBlock.SetTerminator(llvm.NewBr1Instr(nextBlock))
		return nextBlock, false
	}

}

func (n *LoopStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) (*llvm.Block, bool) {
	entryBlock := fn.NewBlock()
	b.AddChild(entryBlock)
	b.SetTerminator(llvm.NewBr1Instr(entryBlock))

	loopBlock := fn.NewBlock()
	entryBlock.AddChild(loopBlock)
	exitBlock := fn.NewBlock()
	entryBlock.AddChild(exitBlock)
	cond := n.cond.ResolveRVal(st, p, fn, entryBlock)
	entryBlock.SetTerminator(llvm.NewBr2Instr(cond, loopBlock, exitBlock))

	loopReturns := false
	for _, stmt := range n.body {
		loopBlock, loopReturns = stmt.ResolveLLVM(st, p, fn, loopBlock)
		if loopReturns {
			break
		}
	}
	if !loopReturns {
		loopBlock.AddChild(entryBlock)
		loopBlock.SetTerminator(llvm.NewBr1Instr(entryBlock))
	}

	return exitBlock, false
}

func (n *ReturnStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) (*llvm.Block, bool) {
	if n.expr == nil {
		b.SetTerminator(llvm.NewRetInstr(llvm.VOID_VAL))
	} else {
		val := n.expr.ResolveRVal(st, p, fn, b)
		b.SetTerminator(llvm.NewRetInstr(val))
	}
	return nil, true
}

func (n *InvocStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) (*llvm.Block, bool) {
	n.expr.ResolveRVal(st, p, fn, b)
	return b, false
}

// ------------ expressions ------------

func (n *InvocExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
	called := p.GetFunc(n.fn)
	args := make([]llvm.Value, len(n.args))
	for i, arg := range n.args {
		args[i] = arg.ResolveRVal(st, p, fn, b)
	}
	call := llvm.NewCallInstr(called, args)

	if called.GetReturnType() == llvm.VOID {
		b.AddInstr(call)
		return nil
	} else {
		reg := fn.NewRegister(called.GetReturnType())
		b.AddInstr(llvm.NewAssignInstr(reg, call))
		return reg
	}
}

func (n *FieldExpr) ResolveLVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
	expr := n.expr.ResolveRVal(st, p, fn, b)
	exprTyId := expr.Ty().(*llvm.Ptr).Deref().(*llvm.StructType).GetId()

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

func (n *FieldExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
	ptr := n.ResolveLVal(st, p, fn, b)
	reg := fn.NewRegister(n.GetType().ToLLVMType(p))
	load := llvm.NewLoadInstr(ptr)
	b.AddInstr(llvm.NewAssignInstr(reg, load))

	return reg
}

func (n *NewptrExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
	ty := p.GetStructType(n.id)
	byteSize := llvm.I32.Const(ty.ByteSize())
	malloc := llvm.NewCallInstr(llvm.CMALLOC, []llvm.Value{byteSize})
	regI8Ptr := fn.NewRegister(llvm.PTR)
	b.AddInstr(llvm.NewAssignInstr(regI8Ptr, malloc))

	ptrTy := llvm.NewPtrType(ty)
	bitcast := llvm.NewBitcastInstr(regI8Ptr, ptrTy)
	reg := fn.NewRegister(ptrTy)
	b.AddInstr(llvm.NewAssignInstr(reg, bitcast))
	return reg
}

func (n *VarExpr) ResolveLVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
	return fn.GetVar(n.id, p)
}

func (n *VarExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
	ptr := n.ResolveLVal(st, p, fn, b)
	reg := fn.NewRegister(n.GetType().ToLLVMType(p))
	load := llvm.NewLoadInstr(ptr)
	b.AddInstr(llvm.NewAssignInstr(reg, load))

	return reg
}

func (n *BinaryExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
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

func (n *UnaryExpr) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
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

func (n *IntLit) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
	return llvm.I64.Const(n.val)
}

func (n *BoolLit) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
	if n.val {
		return llvm.TRUE
	} else {
		return llvm.FALSE
	}
}

func (n *NilLit) ResolveRVal(st st.SymbolTable, p *llvm.Module, fn *llvm.InternFunc, b *llvm.Block) llvm.Value {
	return n.GetType().ToLLVMType(p).(*llvm.Ptr).Null()
}
