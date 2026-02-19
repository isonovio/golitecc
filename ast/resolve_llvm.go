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
	for _, decl := range n.TypeDecls {
		decl.ResolveLLVM(st, p)
	}
	for _, decl := range n.VarDecls {
		decl.ResolveLLVM(st, p)
	}
	for _, decl := range n.FuncDecls {
		decl.ResolveLLVM(st, p)
	}
}

// ------------ declarations ------------

func (n *TypeDecl) ResolveLLVM(st st.SymbolTable, p *llvm.Program) {
	ty := p.GetStructType(n.Id)
	fieldTypes := make([]llvm.Type, len(n.Fields))
	for i, decl := range n.Fields {
		fieldTypes[i] = decl.Ty.ResolveLLVM(p)
	}
	ty.SetFields(fieldTypes)
}

func (n *VarDecl) ResolveLLVM(st st.SymbolTable, p *llvm.Program) {
	ty := n.Ty.ResolveLLVM(p)
	for _, id := range n.Ids {
		p.AddGlobalVar(id, ty)
	}
}

func (n *FuncDecl) ResolveLLVM(st st.SymbolTable, p *llvm.Program) {
	var retTy llvm.Type
	if n.RetType != nil {
		retTy = n.RetType.ResolveLLVM(p)
	} else if n.Id == "main" {
		retTy = llvm.I64
	} else {
		retTy = llvm.VOID
	}

	fn := p.AddInterFunc(n.Id, retTy)
	b := fn.NewBlock(make([]*llvm.Block, 0))

	for _, param := range n.Params {
		ty := param.Ty.ResolveLLVM(p)
		reg, v := fn.AddParam(param.Id, ty)
		b.AddInstr(llvm.NewAllocaInstr(v, ty))
		b.AddInstr(llvm.NewStoreInstr(reg, v))
	}

	for _, decl := range n.VarDecls {
		ty := decl.Ty.ResolveLLVM(p)
		for _, id := range decl.Ids {
			v := fn.AddLocalVar(id, ty)
			b.AddInstr(llvm.NewAllocaInstr(v, ty))
		}
	}

	for _, stmt := range n.Stmts {
		b = stmt.ResolveLLVM(st, p, fn, b)
	}

	if n.Id == "main" {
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
	lval := n.Lval.ResolveLVal(st, p, fn, b)
	rval := n.Rval.ResolveRVal(st, p, fn, b)
	b.AddInstr(llvm.NewStoreInstr(rval, lval))
	return b
}

func (n *PrintStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	fmtStr := p.AddStaticStr(n.fmtStr)
	fmtStrReg := fn.NewRegister(llvm.NewPtrType(llvm.I8))
	b.AddInstr(llvm.NewLoadStaticStr(fmtStrReg, fmtStr))

	exprs := make([]llvm.Accessor, len(n.Exprs)+1)
	exprs[0] = fmtStrReg
	for i, expr := range n.Exprs {
		exprs[i+1] = expr.ResolveRVal(st, p, fn, b)
	}
	reg := fn.NewRegister(llvm.CPRINTF.GetReturnType())
	b.AddInstr(llvm.NewCallInstr(reg, llvm.CPRINTF, exprs))
	return b
}

func (n *ReadStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	fmtStrReg := fn.NewRegister(llvm.NewPtrType(llvm.I8))
	b.AddInstr(llvm.NewLoadStaticStr(fmtStrReg, p.ScanFmtStr))

	lval := n.Lval.ResolveLVal(st, p, fn, b)

	reg := fn.NewRegister(llvm.CSCANF.GetReturnType())
	b.AddInstr(llvm.NewCallInstr(reg, llvm.CSCANF, []llvm.Accessor{fmtStrReg, lval}))
	return b
}

func (n *DeleteStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	expr := n.Expr.ResolveRVal(st, p, fn, b)

	reg := fn.NewRegister(llvm.CFREE.GetReturnType())
	b.AddInstr(llvm.NewCallInstr(reg, llvm.CFREE, []llvm.Accessor{expr}))
	return b
}

func (n *CondStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	thenBlock := fn.NewBlock([]*llvm.Block{b})
	b.AddChild(thenBlock)
	elseBlock := fn.NewBlock([]*llvm.Block{b})
	b.AddChild(elseBlock)
	cond := n.Cond.ResolveRVal(st, p, fn, b)
	b.AddInstr(llvm.NewBr2Instr(cond, thenBlock, elseBlock))

	for _, stmt := range n.Then {
		thenBlock = stmt.ResolveLLVM(st, p, fn, thenBlock)
	}
	for _, stmt := range n.Else {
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
	cond := n.Cond.ResolveRVal(st, p, fn, entryBlock)
	entryBlock.AddInstr(llvm.NewBr2Instr(cond, loopBlock, exitBlock))

	for _, stmt := range n.Body {
		loopBlock = stmt.ResolveLLVM(st, p, fn, loopBlock)
	}

	loopBlock.AddChild(entryBlock)
	loopBlock.AddInstr(llvm.NewBr1Instr(entryBlock))

	return exitBlock
}

func (n *ReturnStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	if n.Expr == nil {
		b.AddInstr(llvm.NewRetVoidInstr())
	} else {
		val := n.Expr.ResolveRVal(st, p, fn, b)
		b.AddInstr(llvm.NewRetValInstr(val))
	}
	return b
}

func (n *InvocStmt) ResolveLLVM(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) *llvm.Block {
	n.Expr.ResolveRVal(st, p, fn, b)
	return b
}

// ------------ expressions ------------

func (e *InvocExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	called := p.GetFunc(e.Fn)
	reg := fn.NewRegister(called.GetReturnType())
	args := make([]llvm.Accessor, len(e.Args))
	for i, arg := range e.Args {
		args[i] = arg.ResolveRVal(st, p, fn, b)
	}
	b.AddInstr(llvm.NewCallInstr(reg, called, args))
	return reg
}

func (n *FieldExpr) ResolveLVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	expr := n.Expr.ResolveRVal(st, p, fn, b)
	exprTyId := expr.GetType().(*llvm.Ptr).Deref().(*llvm.StructType).GetId()

	offset := -1
	for i, param := range st.GetStruct(exprTyId).FieldNames {
		if param == n.Field {
			offset = i
			break
		}
	}
	if offset == -1 {
		panic("field not found")
	}

	reg := fn.NewRegister(llvm.NewPtrType(n.Type.ToLLVMType(p)))
	b.AddInstr(llvm.NewFieldAccessInstr(reg, expr, offset))

	return reg
}

func (n *FieldExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	ptr := n.ResolveLVal(st, p, fn, b)
	reg := fn.NewRegister(n.Type.ToLLVMType(p))
	b.AddInstr(llvm.NewLoadInstr(reg, ptr))

	return reg
}

func (n *NewptrExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	regI8Ptr := fn.NewRegister(llvm.NewPtrType(llvm.I8))
	ty := p.GetStructType(n.Ty)
	literal := llvm.NewLiteral(llvm.I32, strconv.Itoa(ty.ByteSize()))
	b.AddInstr(llvm.NewCallInstr(regI8Ptr, llvm.CMALLOC, []llvm.Accessor{literal}))

	reg := fn.NewRegister(llvm.NewPtrType(ty))
	b.AddInstr(llvm.NewBitcastInstr(reg, regI8Ptr))
	return reg
}

func (n *VarExpr) ResolveLVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	return fn.GetVar(n.Id, p)
}

func (n *VarExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	ptr := n.ResolveLVal(st, p, fn, b)
	reg := fn.NewRegister(n.Type.ToLLVMType(p))
	b.AddInstr(llvm.NewLoadInstr(reg, ptr))

	return reg
}

func (n *BinaryExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	// var exprTy internal.Type
	// exprTy = n.Lhs.GetType()
	// if exprTy == internal.NIL {
	// 	exprTy = n.Rhs.GetType()
	// }
	lhs := n.Lhs.ResolveRVal(st, p, fn, b)
	rhs := n.Rhs.ResolveRVal(st, p, fn, b)

	var reg *llvm.Register
	if op, icmp := internal.BinOpLLVM(n.op); icmp {
		reg = fn.NewRegister(llvm.I1)
		b.AddInstr(llvm.NewIcmpInstr(reg, op, lhs, rhs))

	} else {
		reg = fn.NewRegister(n.Type.ToLLVMType(p))
		b.AddInstr(llvm.NewBinOpInstr(reg, op, lhs, rhs))
	}
	return reg
}

func (n *UnaryExpr) ResolveRVal(st st.SymbolTable, p *llvm.Program, fn *llvm.InternFunc, b *llvm.Block) llvm.Accessor {
	expr := n.Expr.ResolveRVal(st, p, fn, b)
	reg := fn.NewRegister(n.Type.ToLLVMType(p))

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
