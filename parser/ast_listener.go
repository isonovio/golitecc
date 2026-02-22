package parser

import (
	"fmt"
	"golite/ast"
	"golite/internal"
	"golite/token"
	"strconv"

	"github.com/antlr/antlr4/runtime/Go/antlr/v4"
)

func (parser *parserWrapper) ExitProgram(ctx *ProgramContext) {
	line, col, key := GetTokenInfo(ctx)

	var typedecls []*ast.TypeDef
	for _, declCtx := range ctx.AllTypeDecl() {
		_, _, declKey := GetTokenInfo(declCtx)
		decl := parser.nodes[declKey].(*ast.TypeDef)
		typedecls = append(typedecls, decl)
	}

	var vardecls []*ast.VarDecl
	for _, declCtx := range ctx.AllVarDecl() {
		_, _, declKey := GetTokenInfo(declCtx)
		decl := parser.nodes[declKey].(*ast.VarDecl)
		vardecls = append(vardecls, decl)
	}

	var funcdecls []*ast.FuncDef
	for _, declCtx := range ctx.AllFuncDecl() {
		_, _, declKey := GetTokenInfo(declCtx)
		decl := parser.nodes[declKey].(*ast.FuncDef)
		funcdecls = append(funcdecls, decl)
	}

	parser.nodes[key] = ast.NewProgram(token.NewToken(line, col), typedecls, vardecls, funcdecls)
}

func (parser *parserWrapper) ExitTypeDecl(ctx *TypeDeclContext) {
	line, col, key := GetTokenInfo(ctx)

	id := ctx.ID().GetText()

	var fields []*ast.FieldDecl
	for _, fieldCtx := range ctx.AllFieldDecl() {
		_, _, fieldKey := GetTokenInfo(fieldCtx)
		field := parser.nodes[fieldKey].(*ast.FieldDecl)
		fields = append(fields, field)
	}

	parser.nodes[key] = ast.NewTypeDef(token.NewToken(line, col), id, fields)
}

func (parser *parserWrapper) ExitVarDecl(ctx *VarDeclContext) {
	line, col, key := GetTokenInfo(ctx)

	var ids []string
	for _, idCtx := range ctx.AllID() {
		id := idCtx.GetText()
		ids = append(ids, id)
	}

	tyCtx := ctx.Type_()
	_, _, tyKey := GetTokenInfo(tyCtx)
	ty := parser.nodes[tyKey].(ast.Type)

	parser.nodes[key] = ast.NewVarDecl(token.NewToken(line, col), ids, ty)
}

func (parser *parserWrapper) ExitFuncDecl(ctx *FuncDeclContext) {
	line, col, key := GetTokenInfo(ctx)

	id := ctx.ID().GetText()
	var params []*ast.FieldDecl
	for _, paramCtx := range ctx.AllFieldDecl() {
		_, _, paramKey := GetTokenInfo(paramCtx)
		param := parser.nodes[paramKey].(*ast.FieldDecl)
		params = append(params, param)
	}

	var retType ast.Type
	if tyCtx := ctx.Type_(); tyCtx != nil {
		_, _, tyKey := GetTokenInfo(tyCtx)
		retType = parser.nodes[tyKey].(ast.Type)
	}

	var vardecls []*ast.VarDecl
	for _, declCtx := range ctx.AllVarDecl() {
		_, _, declKey := GetTokenInfo(declCtx)
		decl := parser.nodes[declKey].(*ast.VarDecl)
		vardecls = append(vardecls, decl)
	}

	var stmts []ast.Statement
	for _, stmtCtx := range ctx.AllStmt() {
		_, _, stmtKey := GetTokenInfo(stmtCtx)
		stmt := parser.nodes[stmtKey].(ast.Statement)
		stmts = append(stmts, stmt)
	}

	parser.nodes[key] = ast.NewFuncDef(token.NewToken(line, col), id, params, retType, vardecls, stmts)
}

func (parser *parserWrapper) ExitStmt(ctx *StmtContext) {
	_, _, key := GetTokenInfo(ctx)
	if stmtCtx := ctx.AssignStmt(); stmtCtx != nil {
		_, _, stmtKey := GetTokenInfo(stmtCtx)
		parser.nodes[key] = parser.nodes[stmtKey].(*ast.AssignStmt)
	} else if stmtCtx := ctx.PrintStmt(); stmtCtx != nil {
		_, _, stmtKey := GetTokenInfo(stmtCtx)
		parser.nodes[key] = parser.nodes[stmtKey].(*ast.PrintStmt)
	} else if stmtCtx := ctx.ReadStmt(); stmtCtx != nil {
		_, _, stmtKey := GetTokenInfo(stmtCtx)
		parser.nodes[key] = parser.nodes[stmtKey].(*ast.ReadStmt)
	} else if stmtCtx := ctx.DeleteStmt(); stmtCtx != nil {
		_, _, stmtKey := GetTokenInfo(stmtCtx)
		parser.nodes[key] = parser.nodes[stmtKey].(*ast.DeleteStmt)
	} else if stmtCtx := ctx.CondStmt(); stmtCtx != nil {
		_, _, stmtKey := GetTokenInfo(stmtCtx)
		parser.nodes[key] = parser.nodes[stmtKey].(*ast.CondStmt)
	} else if stmtCtx := ctx.LoopStmt(); stmtCtx != nil {
		_, _, stmtKey := GetTokenInfo(stmtCtx)
		parser.nodes[key] = parser.nodes[stmtKey].(*ast.LoopStmt)
	} else if stmtCtx := ctx.ReturnStmt(); stmtCtx != nil {
		_, _, stmtKey := GetTokenInfo(stmtCtx)
		parser.nodes[key] = parser.nodes[stmtKey].(*ast.ReturnStmt)
	} else if stmtCtx := ctx.InvocStmt(); stmtCtx != nil {
		_, _, stmtKey := GetTokenInfo(stmtCtx)
		parser.nodes[key] = parser.nodes[stmtKey].(*ast.InvocStmt)
	} else {
		astPanic(ctx, "unexpected statement type")
	}
}

func (parser *parserWrapper) ExitBlock(ctx *BlockContext) {
	line, col, key := GetTokenInfo(ctx)

	var stmts []ast.Statement
	for _, stmtCtx := range ctx.AllStmt() {
		_, _, stmtKey := GetTokenInfo(stmtCtx)
		stmt := parser.nodes[stmtKey].(ast.Statement)
		stmts = append(stmts, stmt)
	}

	parser.nodes[key] = ast.NewBlock(token.NewToken(line, col), stmts)
}

func (parser *parserWrapper) ExitAssignStmt(ctx *AssignStmtContext) {
	line, col, key := GetTokenInfo(ctx)

	lvalCtx := ctx.Lvalue()
	_, _, lvalKey := GetTokenInfo(lvalCtx)
	lval := parser.nodes[lvalKey].(ast.LValue)

	rvalCtx := ctx.Expr()
	_, _, rvalKey := GetTokenInfo(rvalCtx)
	rval := parser.nodes[rvalKey].(ast.Expression)

	parser.nodes[key] = ast.NewAssignStmt(token.NewToken(line, col), lval, rval)
}

func (parser *parserWrapper) ExitPrintStmt(ctx *PrintStmtContext) {
	line, col, key := GetTokenInfo(ctx)

	fmtStr := ctx.STR().GetText()
	fmtStr = fmtStr[1 : len(fmtStr)-1] // remove quotes

	var exprs []ast.Expression
	for _, exprCtx := range ctx.AllExpr() {
		_, _, exprKey := GetTokenInfo(exprCtx)
		expr := parser.nodes[exprKey].(ast.Expression)
		exprs = append(exprs, expr)
	}

	parser.nodes[key] = ast.NewPrintStmt(token.NewToken(line, col), fmtStr, exprs)
}

func (parser *parserWrapper) ExitReadStmt(ctx *ReadStmtContext) {
	line, col, key := GetTokenInfo(ctx)

	lvalCtx := ctx.Lvalue()
	_, _, lvalKey := GetTokenInfo(lvalCtx)
	lval := parser.nodes[lvalKey].(ast.LValue)

	parser.nodes[key] = ast.NewReadStmt(token.NewToken(line, col), lval)
}

func (parser *parserWrapper) ExitDeleteStmt(ctx *DeleteStmtContext) {
	line, col, key := GetTokenInfo(ctx)

	exprCtx := ctx.Expr()
	_, _, exprKey := GetTokenInfo(exprCtx)
	expr := parser.nodes[exprKey].(ast.Expression)

	parser.nodes[key] = ast.NewDeleteStmt(token.NewToken(line, col), expr)
}

func (parser *parserWrapper) ExitCondStmt(ctx *CondStmtContext) {
	line, col, key := GetTokenInfo(ctx)

	condCtx := ctx.Expr()
	_, _, condKey := GetTokenInfo(condCtx)
	cond := parser.nodes[condKey].(ast.Expression)

	blockCtxs := ctx.AllBlock()

	_, _, trueBlockKey := GetTokenInfo(blockCtxs[0])
	trueBlock := parser.nodes[trueBlockKey].(*ast.Block).GetStmts()

	var falseBlock []ast.Statement
	if len(blockCtxs) > 1 {
		_, _, falseBlockKey := GetTokenInfo(blockCtxs[1])
		falseBlock = parser.nodes[falseBlockKey].(*ast.Block).GetStmts()
	}

	parser.nodes[key] = ast.NewCondStmt(token.NewToken(line, col), cond, trueBlock, falseBlock)
}

func (parser *parserWrapper) ExitLoopStmt(ctx *LoopStmtContext) {
	line, col, key := GetTokenInfo(ctx)

	condCtx := ctx.Expr()
	_, _, condKey := GetTokenInfo(condCtx)
	cond := parser.nodes[condKey].(ast.Expression)

	blockCtx := ctx.Block()
	_, _, blockKey := GetTokenInfo(blockCtx)
	block := parser.nodes[blockKey].(*ast.Block).GetStmts()

	parser.nodes[key] = ast.NewLoopStmt(token.NewToken(line, col), cond, block)
}

func (parser *parserWrapper) ExitReturnStmt(ctx *ReturnStmtContext) {
	line, col, key := GetTokenInfo(ctx)

	var expr ast.Expression
	if exprCtx := ctx.Expr(); exprCtx != nil {
		_, _, exprKey := GetTokenInfo(exprCtx)
		expr = parser.nodes[exprKey].(ast.Expression)
	}

	parser.nodes[key] = ast.NewReturnStmt(token.NewToken(line, col), expr)
}

func (parser *parserWrapper) ExitInvocStmt(ctx *InvocStmtContext) {
	line, col, key := GetTokenInfo(ctx)

	exprCtx := ctx.InvocExpr()
	_, _, exprKey := GetTokenInfo(exprCtx)
	expr := parser.nodes[exprKey].(*ast.InvocExpr)
	parser.nodes[key] = ast.NewInvocStmt(token.NewToken(line, col), expr)
}

func (parser *parserWrapper) ExitExpr(ctx *ExprContext) {
	line, col, key := GetTokenInfo(ctx)

	termCtxs := ctx.AllAndTerm()
	_, _, lhsKey := GetTokenInfo(termCtxs[0])
	lhs := parser.nodes[lhsKey].(ast.Expression)
	for _, rhsCtx := range termCtxs[1:] {
		_, _, rhsKey := GetTokenInfo(rhsCtx)
		rhs := parser.nodes[rhsKey].(ast.Expression)
		lhs = ast.NewBinaryExpr(token.NewToken(line, col), internal.OR, lhs, rhs)
	}
	parser.nodes[key] = lhs
}

func (parser *parserWrapper) ExitAndTerm(ctx *AndTermContext) {
	line, col, key := GetTokenInfo(ctx)

	termCtxs := ctx.AllEqTerm()
	_, _, lhsKey := GetTokenInfo(termCtxs[0])
	lhs := parser.nodes[lhsKey].(ast.Expression)
	for _, rhsCtx := range termCtxs[1:] {
		_, _, rhsKey := GetTokenInfo(rhsCtx)
		rhs := parser.nodes[rhsKey].(ast.Expression)
		lhs = ast.NewBinaryExpr(token.NewToken(line, col), internal.AND, lhs, rhs)
	}
	parser.nodes[key] = lhs
}

func (parser *parserWrapper) ExitEqTerm(ctx *EqTermContext) {
	line, col, key := GetTokenInfo(ctx)

	termCtxs := ctx.AllRelTerm()
	opCtxs := ctx.AllEqOp()
	_, _, lhsKey := GetTokenInfo(termCtxs[0])
	lhs := parser.nodes[lhsKey].(ast.Expression)
	for i, rhsCtx := range termCtxs[1:] {
		_, _, rhsKey := GetTokenInfo(rhsCtx)
		rhs := parser.nodes[rhsKey].(ast.Expression)
		_, _, opKey := GetTokenInfo(opCtxs[i])
		op := parser.nodes[opKey].(*ast.BinOpNode)
		lhs = ast.NewBinaryExpr(token.NewToken(line, col), op.GetOp(), lhs, rhs)
	}
	parser.nodes[key] = lhs
}

func (parser *parserWrapper) ExitEqOp(ctx *EqOpContext) {
	line, col, key := GetTokenInfo(ctx)

	var op internal.BinOp
	if ctx.EQEQ() != nil {
		op = internal.EQ
	} else if ctx.EXCLEQ() != nil {
		op = internal.NEQ
	} else {
		astPanic(ctx, "unexpected equality operator")
	}

	parser.nodes[key] = ast.NewBinOpNode(token.NewToken(line, col), op)
}

func (parser *parserWrapper) ExitRelTerm(ctx *RelTermContext) {
	line, col, key := GetTokenInfo(ctx)

	termCtxs := ctx.AllAddTerm()
	opCtxs := ctx.AllRelOp()
	_, _, lhsKey := GetTokenInfo(termCtxs[0])
	lhs := parser.nodes[lhsKey].(ast.Expression)
	for i, rhsCtx := range termCtxs[1:] {
		_, _, rhsKey := GetTokenInfo(rhsCtx)
		rhs := parser.nodes[rhsKey].(ast.Expression)
		_, _, opKey := GetTokenInfo(opCtxs[i])
		op := parser.nodes[opKey].(*ast.BinOpNode)
		lhs = ast.NewBinaryExpr(token.NewToken(line, col), op.GetOp(), lhs, rhs)
	}
	parser.nodes[key] = lhs
}

func (parser *parserWrapper) ExitRelOp(ctx *RelOpContext) {
	line, col, key := GetTokenInfo(ctx)

	var op internal.BinOp
	if ctx.GT() != nil {
		op = internal.GT
	} else if ctx.GTEQ() != nil {
		op = internal.GE
	} else if ctx.LT() != nil {
		op = internal.LT
	} else if ctx.LTEQ() != nil {
		op = internal.LE
	} else {
		astPanic(ctx, "unexpected relational operator")
	}

	parser.nodes[key] = ast.NewBinOpNode(token.NewToken(line, col), op)
}

func (parser *parserWrapper) ExitAddTerm(ctx *AddTermContext) {
	line, col, key := GetTokenInfo(ctx)

	termCtxs := ctx.AllMultTerm()
	opCtxs := ctx.AllAddOp()
	_, _, lhsKey := GetTokenInfo(termCtxs[0])
	lhs := parser.nodes[lhsKey].(ast.Expression)
	for i, rhsCtx := range termCtxs[1:] {
		_, _, rhsKey := GetTokenInfo(rhsCtx)
		rhs := parser.nodes[rhsKey].(ast.Expression)
		_, _, opKey := GetTokenInfo(opCtxs[i])
		op := parser.nodes[opKey].(*ast.BinOpNode)
		lhs = ast.NewBinaryExpr(token.NewToken(line, col), op.GetOp(), lhs, rhs)
	}
	parser.nodes[key] = lhs
}

func (parser *parserWrapper) ExitAddOp(ctx *AddOpContext) {
	line, col, key := GetTokenInfo(ctx)

	var op internal.BinOp
	if ctx.PLUS() != nil {
		op = internal.PLUS
	} else if ctx.MINUS() != nil {
		op = internal.MINUS
	} else {
		astPanic(ctx, "unexpected additive operator")
	}

	parser.nodes[key] = ast.NewBinOpNode(token.NewToken(line, col), op)
}

func (parser *parserWrapper) ExitMultTerm(ctx *MultTermContext) {
	line, col, key := GetTokenInfo(ctx)

	termCtxs := ctx.AllUnaryTerm()
	opCtxs := ctx.AllMultOp()
	_, _, lhsKey := GetTokenInfo(termCtxs[0])
	lhs := parser.nodes[lhsKey].(ast.Expression)
	for i, rhsCtx := range termCtxs[1:] {
		_, _, rhsKey := GetTokenInfo(rhsCtx)
		rhs := parser.nodes[rhsKey].(ast.Expression)
		_, _, opKey := GetTokenInfo(opCtxs[i])
		op := parser.nodes[opKey].(*ast.BinOpNode)
		lhs = ast.NewBinaryExpr(token.NewToken(line, col), op.GetOp(), lhs, rhs)
	}
	parser.nodes[key] = lhs
}

func (parser *parserWrapper) ExitMultOp(ctx *MultOpContext) {
	line, col, key := GetTokenInfo(ctx)

	var op internal.BinOp
	if ctx.ASTERISK() != nil {
		op = internal.MUL
	} else if ctx.FSLASH() != nil {
		op = internal.DIV
	} else {
		astPanic(ctx, "unexpected multiplicative operator")
	}

	parser.nodes[key] = ast.NewBinOpNode(token.NewToken(line, col), op)
}

func (parser *parserWrapper) ExitUnaryTerm(ctx *UnaryTermContext) {
	line, col, key := GetTokenInfo(ctx)

	exprCtx := ctx.SelectorTerm()
	_, _, exprKey := GetTokenInfo(exprCtx)
	expr := parser.nodes[exprKey].(ast.Expression)

	if ctx.EXCL() != nil {
		parser.nodes[key] = ast.NewUnaryExpr(token.NewToken(line, col), internal.NOT, expr)
	} else if ctx.MINUS() != nil {
		parser.nodes[key] = ast.NewUnaryExpr(token.NewToken(line, col), internal.NEG, expr)
	} else {
		parser.nodes[key] = expr
	}
}

func (parser *parserWrapper) ExitSelectorTerm(ctx *SelectorTermContext) {
	line, col, key := GetTokenInfo(ctx)

	exprCtx := ctx.Factor()
	_, _, exprKey := GetTokenInfo(exprCtx)
	expr := parser.nodes[exprKey].(ast.Expression)
	for _, fieldNode := range ctx.AllID() {
		expr = ast.NewFieldExpr(token.NewToken(line, col), expr, fieldNode.GetText())
	}

	parser.nodes[key] = expr
}

func (parser *parserWrapper) ExitFactor(ctx *FactorContext) {
	line, col, key := GetTokenInfo(ctx)

	if exprCtx := ctx.Expr(); exprCtx != nil {
		_, _, exprKey := GetTokenInfo(exprCtx)
		parser.nodes[key] = parser.nodes[exprKey].(ast.Expression)
	} else if idNode := ctx.ID(); idNode != nil {
		parser.nodes[key] = ast.NewVarExpr(token.NewToken(line, col), idNode.GetText())
	} else if exprCtx := ctx.InvocExpr(); exprCtx != nil {
		_, _, exprKey := GetTokenInfo(exprCtx)
		parser.nodes[key] = parser.nodes[exprKey].(*ast.InvocExpr)
	} else if numNode := ctx.NUM(); numNode != nil {
		val, err := strconv.Atoi(numNode.GetText())
		if err != nil {
			astPanic(ctx, "cannot convert to integer")
		}
		parser.nodes[key] = ast.NewIntLit(token.NewToken(line, col), val)
	} else if exprCtx := ctx.NewptrExpr(); exprCtx != nil {
		_, _, exprKey := GetTokenInfo(exprCtx)
		parser.nodes[key] = parser.nodes[exprKey].(*ast.NewptrExpr)
	} else if trueNode := ctx.TRUE(); trueNode != nil {
		parser.nodes[key] = ast.NewBoolLit(token.NewToken(line, col), true)
	} else if falseNode := ctx.FALSE(); falseNode != nil {
		parser.nodes[key] = ast.NewBoolLit(token.NewToken(line, col), false)
	} else if nilNode := ctx.NIL(); nilNode != nil {
		parser.nodes[key] = ast.NewNilLit(token.NewToken(line, col))
	} else {
		astPanic(ctx, "unexpected factor")
	}
}

func (parser *parserWrapper) ExitInvocExpr(ctx *InvocExprContext) {
	line, col, key := GetTokenInfo(ctx)

	fn := ctx.ID().GetText()

	var args []ast.Expression
	for _, argNode := range ctx.AllExpr() {
		_, _, argKey := GetTokenInfo(argNode)
		arg := parser.nodes[argKey].(ast.Expression)
		args = append(args, arg)
	}

	parser.nodes[key] = ast.NewInvocExpr(token.NewToken(line, col), fn, args)
}

func (parser *parserWrapper) ExitNewptrExpr(ctx *NewptrExprContext) {
	line, col, key := GetTokenInfo(ctx)

	ty := ctx.ID().GetText()

	parser.nodes[key] = ast.NewNewptrExpr(token.NewToken(line, col), ty)
}

func (parser *parserWrapper) ExitType(ctx *TypeContext) {
	line, col, key := GetTokenInfo(ctx)

	if intNode := ctx.INT(); intNode != nil {
		parser.nodes[key] = ast.NewIntType(token.NewToken(line, col))
	} else if boolNode := ctx.BOOL(); boolNode != nil {
		parser.nodes[key] = ast.NewBoolType(token.NewToken(line, col))
	} else if idNode := ctx.ID(); idNode != nil {
		parser.nodes[key] = ast.NewStructPtrType(token.NewToken(line, col), idNode.GetText())
	} else {
		astPanic(ctx, "unexpected type")
	}
}

func (parser *parserWrapper) ExitFieldDecl(ctx *FieldDeclContext) {
	line, col, key := GetTokenInfo(ctx)

	id := ctx.ID().GetText()

	tyCtx := ctx.Type_()
	_, _, tyKey := GetTokenInfo(tyCtx)
	ty := parser.nodes[tyKey].(ast.Type)

	parser.nodes[key] = ast.NewFieldDecl(token.NewToken(line, col), id, ty)
}

func (parser *parserWrapper) ExitLvalue(ctx *LvalueContext) {
	line, col, key := GetTokenInfo(ctx)

	idNodes := ctx.AllID()
	var expr ast.Expression
	expr = ast.NewVarExpr(token.NewToken(line, col), idNodes[0].GetText())
	for _, idNode := range idNodes[1:] {
		expr = ast.NewFieldExpr(token.NewToken(line, col), expr, idNode.GetText())
	}

	parser.nodes[key] = expr
}

// ------------ utils ------------

// GetTokenInfo gerates a unique key for each node in the ParserTree
func GetTokenInfo(ctx antlr.ParserRuleContext) (int, int, string) {
	line := ctx.GetStart().GetLine()
	column := ctx.GetStart().GetColumn()
	key := fmt.Sprintf("%d,%d", line, column)
	return line, column, key
}

func astPanic(ctx antlr.ParserRuleContext, msg string) {
	line, col, _ := GetTokenInfo(ctx)
	panic(fmt.Sprintf("<%4d,%4d> parser bug: %s: %s", line, col, msg, ctx.GetText()))

}
