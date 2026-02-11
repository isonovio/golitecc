package sa

import (
	"fmt"
	"golite/ast"
	"golite/context"
)

type NameResolver struct {
	Errors []*context.CompilerError
	Tables *SymbolTables
}

func NewNameResolver(errors []*context.CompilerError, tables *SymbolTables) *NameResolver {
	return &NameResolver{errors, tables}
}

func (nr *NameResolver) ResolveExpression(astExpression ast.Expression) {
	switch expr := astExpression.(type) {
	case *ast.VarExpr:
		if !nr.Tables.global.Contains(expr.Id) {
			msg := fmt.Sprintf("Variable '%s' does not exist", expr.String())
			nr.Errors = append(nr.Errors, &context.CompilerError{expr.Line, expr.Col, msg, context.SEMANTIC_ANALYSIS})
		}
	case *ast.BinaryExpr:
		nr.ResolveExpression(expr.Lhs)
		nr.ResolveExpression(expr.Rhs)
	case *ast.UnaryExpr:
		nr.ResolveExpression(expr.Expr)
	case *ast.InvocExpr:
		if !nr.Tables.functions.Contains(expr.Fn) {
			msg := fmt.Sprintf("Function '%s' does not exist", expr.Fn)
			nr.Errors = append(nr.Errors, &context.CompilerError{expr.Line, expr.Col, msg, context.SEMANTIC_ANALYSIS})
		}
	case *ast.NewptrExpr:
		if !nr.Tables.global.Contains(expr.Ty) {
			msg := fmt.Sprintf("Type '%s' does not exist", expr.Ty)
			nr.Errors = append(nr.Errors, &context.CompilerError{expr.Line, expr.Col, msg, context.SEMANTIC_ANALYSIS})
		}
	case *ast.FieldExpr:
		//TODO;
	default:
		return
	}
}

func (nr *NameResolver) ResolveStatement(astStatement ast.Statement) {
	switch stmt := astStatement.(type) {

	case *ast.AssignStmt:
		if !nr.Tables.global.Contains(stmt.Lval.String()) {
			msg := fmt.Sprintf("Variable '%s' has not been declared not exist", stmt.Lval)
			nr.Errors = append(nr.Errors, &context.CompilerError{stmt.Line, stmt.Col, msg, context.SEMANTIC_ANALYSIS})
		}
		nr.ResolveExpression(stmt.Rval)
	case *ast.PrintStmt:
		for _, e := range stmt.Exprs {
			nr.ResolveExpression(e)
		}
	case *ast.ReturnStmt:
		nr.ResolveExpression(stmt.Expr)
	case *ast.CondStmt:
		nr.ResolveExpression(stmt.Cond)
		for _, s := range stmt.TrueBlock {
			nr.ResolveStatement(s)
		}
		for _, s := range stmt.FalseBlock {
			nr.ResolveStatement(s)
		}
	}
}
