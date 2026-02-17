package ast

import (
	"golite/context"
	"golite/st"
)

// ------------ Program ------------

func (p *Program) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, decl := range p.TypeDecls {
		errors = decl.ResolveNames(st, errors)
	}
	for _, decl := range p.VarDecls {
		errors = decl.ResolveNames(st, errors)
	}
	for _, decl := range p.FuncDecls {
		errors = decl.ResolveNames(st, errors)
	}

	if entry := st.GetFunc("main"); entry == nil {
		msg := "main function not found"
		errors = append(errors, context.NewLocalError(p.Token, msg))
	}

	return errors
}

// ------------ Declarations ------------

func (d *TypeDecl) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, field := range d.Fields {
		errors = field.ResolveNames(st, errors)
	}
	return errors
}

func (d *VarDecl) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = d.Ty.ResolveNames(st, errors)
	return errors
}

func (d *FuncDecl) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if d.Id == "main" {
		if len(d.Params) != 0 {
			msg := "main function cannot have parameters"
			errors = append(errors, context.NewLocalError(d.Params[0].GetToken(), msg))
		}
		if d.RetType != nil {
			msg := "main function cannot have return type"
			errors = append(errors, context.NewLocalError(d.RetType.GetToken(), msg))
		}
	}

	for _, param := range d.Params {
		errors = param.ResolveNames(st, errors)
	}
	if d.RetType != nil {
		errors = d.RetType.ResolveNames(st, errors)
	}
	for _, decl := range d.VarDecls {
		errors = decl.ResolveNames(st, errors)
	}
	localTable := st.GetFunc(d.Id).LocalTable
	for _, stmt := range d.Stmts {
		errors = stmt.ResolveNames(localTable, errors)
	}
	return errors
}

// ------------ Type ------------

func (t *IntType) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (t *BoolType) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (s *StructPtrType) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if entry := st.GetStruct(s.id); entry == nil {
		err := context.NewLocalError(s.Token, "struct is not defined: "+s.id)
		errors = append(errors, err)
	}
	return errors
}

func (f *FieldDecl) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = f.Ty.ResolveNames(st, errors)
	return errors
}

// ------------ Statements ------------

func (a *AssignStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = a.Lval.ResolveNames(st, errors)
	errors = a.Rval.ResolveNames(st, errors)
	return errors
}

func (p *PrintStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, expr := range p.Exprs {
		errors = expr.ResolveNames(st, errors)
	}
	return errors
}

func (r *ReadStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = r.Lval.ResolveNames(st, errors)
	return errors
}

func (d *DeleteStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = d.Expr.ResolveNames(st, errors)
	return errors
}

func (c *CondStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = c.Cond.ResolveNames(st, errors)
	for _, stmt := range c.Then {
		errors = stmt.ResolveNames(st, errors)
	}
	for _, stmt := range c.Else {
		errors = stmt.ResolveNames(st, errors)
	}
	return errors
}

func (l *LoopStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = l.Cond.ResolveNames(st, errors)
	for _, stmt := range l.Body {
		errors = stmt.ResolveNames(st, errors)
	}
	return errors
}

func (r *ReturnStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if r.Expr != nil {
		errors = r.Expr.ResolveNames(st, errors)
	}
	return errors
}

func (i *InvocStmt) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = i.Expr.ResolveNames(st, errors)
	return errors
}

// ------------ Expressions ------------

func (i *InvocExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if entry := st.GetFunc(i.Fn); entry == nil {
		errors = append(errors, context.NewLocalError(i.GetToken(), "function is not defined: "+i.Fn))
	}
	for _, arg := range i.Args {
		errors = arg.ResolveNames(st, errors)
	}
	return errors
}

func (f *FieldExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = f.Expr.ResolveNames(st, errors)
	return errors
}

func (n *NewptrExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if entry := st.GetStruct(n.Ty); entry == nil {
		errors = append(errors, context.NewLocalError(n.GetToken(), "type is not defined: "+n.Ty))
	}
	return errors
}

func (v *VarExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if entry := st.GetVar(v.Id); entry == nil {
		errors = append(errors, context.NewLocalError(v.GetToken(), "variable is not declared: "+v.Id))
	}
	return errors
}

func (b *BinaryExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = b.Lhs.ResolveNames(st, errors)
	errors = b.Rhs.ResolveNames(st, errors)
	return errors
}

func (u *UnaryExpr) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = u.Expr.ResolveNames(st, errors)
	return errors
}

// ------------ Literal ------------

func (*IntLit) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (*BoolLit) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (*NilLit) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

// ------------ Helpers ------------

func (b *Block) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, stmt := range b.Stmts {
		errors = stmt.ResolveNames(st, errors)
	}
	return errors
}

func (b *BinOpNode) ResolveNames(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}
