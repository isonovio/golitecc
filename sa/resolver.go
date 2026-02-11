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

func (nr *NameResolver) GetErrors() []*context.CompilerError {
	return nr.Errors
}

func NewNameResolver(errors []*context.CompilerError, tables *SymbolTables) *NameResolver {
	return &NameResolver{errors, tables}
}

func (nr *NameResolver) ResolveExpression(astExpression ast.Expression) {
	switch expr := astExpression.(type) {
	case *ast.VarExpr:
		if !nr.Tables.global.Contains(expr.Id) {
			msg := fmt.Sprintf("Variable '%s' does not exist", expr.String())
			nr.Errors = append(nr.Errors, &context.CompilerError{expr.Line, expr.Col, msg, context.NAME_CHECK})
		}
	case *ast.BinaryExpr:
		nr.ResolveExpression(expr.Lhs)
		nr.ResolveExpression(expr.Rhs)
	case *ast.UnaryExpr:
		nr.ResolveExpression(expr.Expr)
	case *ast.InvocExpr:
		if !nr.Tables.functions.Contains(expr.Fn) {
			msg := fmt.Sprintf("Function '%s' does not exist", expr.Fn)
			nr.Errors = append(nr.Errors, &context.CompilerError{expr.Line, expr.Col, msg, context.NAME_CHECK})
		}
	case *ast.NewptrExpr:
		if !nr.Tables.global.Contains(expr.Ty) {
			msg := fmt.Sprintf("Type '%s' does not exist", expr.Ty)
			nr.Errors = append(nr.Errors, &context.CompilerError{expr.Line, expr.Col, msg, context.NAME_CHECK})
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
			nr.Errors = append(nr.Errors, &context.CompilerError{stmt.Line, stmt.Col, msg, context.NAME_CHECK})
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
	case *ast.DeleteStmt:
		nr.ResolveExpression(stmt.Expr)
	case *ast.InvocStmt:
		nr.ResolveExpression(stmt.Expr)
	case *ast.LoopStmt:
		nr.ResolveExpression(stmt.Cond)
		for _, s := range stmt.Block {
			nr.ResolveStatement(s)
		}
	case *ast.ReadStmt:
		nr.ResolveExpression(stmt.Lval)
	default:
		return
	}
}

func (nr *NameResolver) ResolveVarDecls(varDecls []*ast.VarDecl, global *SymbolTable[*VariableTableEntry], scope VariableScope) {
	for _, decl := range varDecls {
		ty := ResolveVarDeclType(decl, nr.Errors)
		for _, id := range decl.Ids {
			entry := NewVariableTableEntry(decl.Token, id, ty, scope)
			resolved := global.Insert(id, entry)
			if resolved != entry {
				msg := fmt.Sprintf("redeclaration of variable '%s'.  Previous declaration at %d:%d", entry.Name,
					resolved.Token.Line, resolved.Token.Col)
				nr.Errors = append(nr.Errors, &context.CompilerError{entry.Token.Line, entry.Token.Col, msg, context.NAME_CHECK})
			}
		}
	}
}

func (nr *NameResolver) ResolveFieldDecls(fieldDecl []*ast.FieldDecl, global *SymbolTable[*VariableTableEntry], scope VariableScope) []*VariableTableEntry {
	var entries []*VariableTableEntry
	for _, decl := range fieldDecl {
		ty := ResolveFieldDeclType(decl, nr.Errors)
		entry := NewVariableTableEntry(decl.Token, decl.Id, ty, scope)
		entries = append(entries, entry)
	}
	return entries
}

func (nr *NameResolver) ResolveAST(program *ast.Program) {

	globals := nr.Tables.global
	funcs := nr.Tables.functions
	types := nr.Tables.types

	for _, decl := range program.Typedecls {
		str := decl.Id
		ty := StringToType(&str)
		entry := NewTypeTableEntry(decl.Token, str, ty)
		types.Insert(str, entry)
	}
	nr.ResolveVarDecls(program.Vardecls, globals, GLOBAL)

	for _, decl := range program.Funcdecls {
		local_st := NewSymbolTable(globals)
		nr.ResolveVarDecls(decl.Vardecls, local_st, LOCAL)
		funcs.Insert(decl.Id, NewFunctionTableEntry(decl.Token, decl.Id, decl.RetType, nr.ResolveFieldDecls(decl.Params, local_st, LOCAL), local_st))
		for _, stmt := range decl.Stmts {
			nr.ResolveStatement(stmt)
		}
	}
}
