package sa

// import (
// 	"fmt"
// 	"golite/ast"
// 	"golite/context"
// )

// type NameResolver struct {
// 	Errors []*context.CompilerError
// 	Tables *SymbolTables
// }

// func (nr *NameResolver) GetErrors() []*context.CompilerError {
// 	return nr.Errors
// }

// func NewNameResolver(errors []*context.CompilerError, tables *SymbolTables) *NameResolver {
// 	return &NameResolver{errors, tables}
// }

// func (nr *NameResolver) ResolveExpression(astExpression ast.Expression, scopedTable *SymbolTable[*VariableTableEntry]) {
// 	switch expr := astExpression.(type) {
// 	case *ast.VarExpr:
// 		if !scopedTable.Contains(expr.Id) {
// 			msg := fmt.Sprintf("variable '%s' does not exist", expr.String())
// 			nr.Errors = append(nr.Errors, &context.CompilerError{expr.Line, expr.Col, msg, context.NAME_CHECK})
// 		}
// 	case *ast.BinaryExpr:
// 		nr.ResolveExpression(expr.Lhs, scopedTable)
// 		nr.ResolveExpression(expr.Rhs, scopedTable)
// 	case *ast.UnaryExpr:
// 		nr.ResolveExpression(expr.Expr, scopedTable)
// 	case *ast.InvocExpr:
// 		if !nr.Tables.functions.Contains(expr.Fn) {
// 			msg := fmt.Sprintf("function '%s' has not been defined yet", expr.Fn)
// 			nr.Errors = append(nr.Errors, &context.CompilerError{expr.Line, expr.Col, msg, context.NAME_CHECK})
// 		}
// 	case *ast.NewptrExpr:
// 		if !scopedTable.Contains(expr.Ty) {
// 			msg := fmt.Sprintf("type '%s' has not been defined", expr.Ty)
// 			nr.Errors = append(nr.Errors, &context.CompilerError{expr.Line, expr.Col, msg, context.NAME_CHECK})
// 		}
// 	case *ast.FieldExpr:

// 	default:
// 		return
// 	}
// }

// func (nr *NameResolver) ResolveStatement(astStatement ast.Statement, scopedTable *SymbolTable[*VariableTableEntry]) {
// 	switch stmt := astStatement.(type) {

// 	case *ast.AssignStmt:
// 		if !scopedTable.Contains(stmt.Lval.String()) {
// 			msg := fmt.Sprintf("variable '%s' has not been declared", stmt.Lval)
// 			nr.Errors = append(nr.Errors, &context.CompilerError{stmt.Line, stmt.Col, msg, context.NAME_CHECK})
// 		}
// 		nr.ResolveExpression(stmt.Rval, scopedTable)
// 	case *ast.PrintStmt:
// 		for _, e := range stmt.Exprs {
// 			nr.ResolveExpression(e, scopedTable)
// 		}
// 	case *ast.ReturnStmt:
// 		nr.ResolveExpression(stmt.Expr, scopedTable)
// 	case *ast.CondStmt:
// 		nr.ResolveExpression(stmt.Cond, scopedTable)
// 		for _, s := range stmt.TrueBlock {
// 			local_st := NewSymbolTable(scopedTable)
// 			nr.ResolveStatement(s, local_st)
// 		}
// 		for _, s := range stmt.FalseBlock {
// 			local_st := NewSymbolTable(scopedTable)
// 			nr.ResolveStatement(s, local_st)
// 		}
// 	case *ast.DeleteStmt:
// 		nr.ResolveExpression(stmt.Expr, scopedTable)
// 	case *ast.InvocStmt:
// 		nr.ResolveExpression(stmt.Expr, scopedTable)
// 	case *ast.LoopStmt:
// 		nr.ResolveExpression(stmt.Cond, scopedTable)
// 		for _, s := range stmt.Block {
// 			local_st := NewSymbolTable(scopedTable)
// 			nr.ResolveStatement(s, local_st)
// 		}
// 	case *ast.ReadStmt:
// 		nr.ResolveExpression(stmt.Lval, scopedTable)
// 	default:
// 		return
// 	}
// }

// func (nr *NameResolver) ResolveVarDecls(varDecls []*ast.VarDecl, global *SymbolTable[*VariableTableEntry], scope VariableScope) {
// 	for _, decl := range varDecls {
// 		ty := ResolveVarDeclType(decl, nr.Errors)
// 		for _, id := range decl.Ids {
// 			entry := NewVariableTableEntry(decl.Token, id, ty, scope)
// 			resolved := global.Insert(id, entry)
// 			if resolved != entry {
// 				msg := fmt.Sprintf("redeclaration of variable '%s'.  Previous declaration at %d:%d", entry.Name,
// 					resolved.Token.Line, resolved.Token.Col)
// 				nr.Errors = append(nr.Errors, &context.CompilerError{entry.Token.Line, entry.Token.Col, msg, context.NAME_CHECK})
// 			}
// 		}
// 	}
// }

// func (nr *NameResolver) ResolveFieldDecls(fieldDecl []*ast.FieldDecl, global *SymbolTable[*VariableTableEntry], scope VariableScope) []*VariableTableEntry {
// 	var entries []*VariableTableEntry
// 	for _, decl := range fieldDecl {
// 		ty := ResolveFieldDeclType(decl, nr.Errors)
// 		entry := NewVariableTableEntry(decl.Token, decl.Id, ty, scope)
// 		entries = append(entries, entry)
// 	}
// 	return entries
// }

// func (nr *NameResolver) ResolveAST(program *ast.Program) {

// 	globals := nr.Tables.global
// 	funcs := nr.Tables.functions
// 	types := nr.Tables.types

// 	for _, decl := range program.TypeDecls {
// 		str := decl.Id
// 		ty := StringToType(&str)
// 		entry := NewTypeTableEntry(decl.Token, decl.Fields, str, ty)
// 		types.Insert(str, entry)

// 		pStr := "*" + str
// 		ty = StringToType(&pStr)
// 		entry = NewTypeTableEntry(decl.Token, decl.Fields, str, ty)
// 		types.Insert(pStr, entry)
// 	}
// 	nr.ResolveVarDecls(program.Vardecls, globals, GLOBAL)

// 	for _, decl := range program.FuncDecls {
// 		local_st := NewSymbolTable(globals)
// 		nr.ResolveVarDecls(decl.Vardecls, local_st, LOCAL)
// 		funcs.Insert(decl.Id, NewFunctionTableEntry(decl.Token, decl.Id, decl.RetType, nr.ResolveFieldDecls(decl.Params, local_st, LOCAL), local_st))
// 		for _, stmt := range decl.Stmts {
// 			nr.ResolveStatement(stmt, local_st)
// 		}
// 	}
// }
