package ast

import (
	"fmt"
	"golite/context"
	"golite/internal"
	"golite/st"
	"strings"
)

// ------------ Program ------------

func (p *Program) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, decl := range p.TypeDecls {
		errors = decl.ResolveTypes(st, errors)
	}
	for _, decl := range p.VarDecls {
		errors = decl.ResolveTypes(st, errors)
	}
	for _, decl := range p.FuncDecls {
		errors = decl.ResolveTypes(st, errors)
	}
	return errors
}

// ------------ Declarations ------------

func (d *TypeDecl) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, field := range d.Fields {
		errors = field.ResolveTypes(st, errors)
	}
	return errors
}

func (d *VarDecl) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = d.Ty.ResolveTypes(st, errors)
	return errors
}

func (d *FuncDecl) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, param := range d.Params {
		errors = param.ResolveTypes(st, errors)
	}
	if d.RetType != nil {
		errors = d.RetType.ResolveTypes(st, errors)
	}
	for _, decl := range d.VarDecls {
		errors = decl.ResolveTypes(st, errors)
	}
	localTable := st.GetFunc(d.Id).LocalTable
	for _, stmt := range d.Stmts {
		errors = stmt.ResolveTypes(localTable, errors)
	}

	return errors
}

// ------------ Type ------------

func (t *IntType) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (t *BoolType) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (s *StructPtrType) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (f *FieldDecl) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = f.Ty.ResolveTypes(st, errors)
	return errors
}

// ------------ Statements ------------

func (a *AssignStmt) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = a.Lval.ResolveTypes(st, errors)
	errors = a.Rval.ResolveTypes(st, errors)

	lvalTy := a.Lval.GetType()
	rvalTy := a.Rval.GetType()
	if !lvalTy.SatisfiedBy(rvalTy) {
		msg := fmt.Sprintf("type mismatch: %s != %s", lvalTy, rvalTy)
		errors = append(errors, context.NewLocalError(a.Token, msg))
	}

	return errors
}

func (p *PrintStmt) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	numPlaceholders := strings.Count(p.fmtStr, "%d")
	if numPlaceholders != len(p.Exprs) {
		msg := fmt.Sprintf("number of placeholders (%d) does not match number of expressions (%d)", numPlaceholders, len(p.Exprs))
		errors = append(errors, context.NewLocalError(p.Token, msg))
	}

	for _, expr := range p.Exprs {
		errors = expr.ResolveTypes(st, errors)
		if expr.GetType() != internal.INT {
			msg := fmt.Sprintf("expression is not an int: %s", expr.GetType())
			errors = append(errors, context.NewLocalError(expr.GetToken(), msg))
		}
	}

	return errors
}

func (r *ReadStmt) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = r.Lval.ResolveTypes(st, errors)
	if r.Lval.GetType() != internal.INT {
		msg := fmt.Sprintf("read expression is not an int: %s", r.Lval.GetType())
		errors = append(errors, context.NewLocalError(r.Lval.GetToken(), msg))
	}
	return errors
}

func (d *DeleteStmt) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = d.Expr.ResolveTypes(st, errors)
	if _, ok := d.Expr.GetType().(*internal.StructPtrType); !ok {
		msg := fmt.Sprintf("delete expression is not a struct pointer: %s", d.Expr.GetType())
		errors = append(errors, context.NewLocalError(d.Expr.GetToken(), msg))
	}
	return errors
}

func (c *CondStmt) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = c.Cond.ResolveTypes(st, errors)
	if c.Cond.GetType() != internal.BOOL {
		msg := fmt.Sprintf("if condition is not bool: %s", c.Cond.GetType())
		errors = append(errors, context.NewLocalError(c.Cond.GetToken(), msg))
	}

	for _, stmt := range c.Then {
		errors = stmt.ResolveTypes(st, errors)
	}
	for _, stmt := range c.Else {
		errors = stmt.ResolveTypes(st, errors)
	}

	return errors
}

func (l *LoopStmt) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = l.Cond.ResolveTypes(st, errors)
	if l.Cond.GetType() != internal.BOOL {
		msg := fmt.Sprintf("loop condition is not bool: %s", l.Cond.GetType())
		errors = append(errors, context.NewLocalError(l.Cond.GetToken(), msg))
	}

	for _, stmt := range l.Body {
		errors = stmt.ResolveTypes(st, errors)
	}
	return errors
}

func (r *ReturnStmt) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	if r.Expr != nil {
		errors = r.Expr.ResolveTypes(st, errors)
	}
	return errors
}

func (i *InvocStmt) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = i.Expr.ResolveTypes(st, errors)
	return errors
}

// ------------ Expressions ------------

func (i *InvocExpr) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	entry := st.GetFunc(i.Fn)
	i.Type = entry.ReturnType

	if len(entry.ParamNames) != len(i.Args) {
		msg := fmt.Sprintf("function %s expects %d arguments, but %d were provided", i.Fn, len(entry.ParamNames), len(i.Args))
		errors = append(errors, context.NewLocalError(i.GetToken(), msg))
	}
	for i, arg := range i.Args {
		errors = arg.ResolveTypes(st, errors)

		argTy := arg.GetType()
		paramTy := entry.Params[entry.ParamNames[i]]
		if !paramTy.SatisfiedBy(argTy) {
			msg := fmt.Sprintf("argument %d expects type %s, got %s", i, paramTy.String(), argTy.String())
			errors = append(errors, context.NewLocalError(arg.GetToken(), msg))
		}
	}
	return errors
}

func (f *FieldExpr) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = f.Expr.ResolveTypes(st, errors)
	exprTy := f.Expr.GetType()

	if structTy, ok := exprTy.(*internal.StructPtrType); !ok {
		f.Type = internal.VOID
		msg := fmt.Sprintf("type %s is not a struct pointer", exprTy.String())
		errors = append(errors, context.NewLocalError(f.GetToken(), msg))
	} else {
		if fieldTy, ok := st.GetStruct(structTy.Id).Fields[f.Field]; !ok {
			f.Type = internal.VOID
			msg := fmt.Sprintf("type %s has no field %s", structTy.Id, f.Field)
			errors = append(errors, context.NewLocalError(f.GetToken(), msg))
		} else {
			f.Type = fieldTy
		}
	}
	return errors
}

func (n *NewptrExpr) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	n.Type = internal.GetStructPtrType(n.Ty)
	return errors
}

func (v *VarExpr) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	v.Type = st.GetVar(v.Id).Ty
	return errors
}

func (b *BinaryExpr) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = b.Lhs.ResolveTypes(st, errors)
	errors = b.Rhs.ResolveTypes(st, errors)
	lhsTy := b.Lhs.GetType()
	rhsTy := b.Rhs.GetType()

	if !lhsTy.SatisfiedBy(lhsTy) && !rhsTy.SatisfiedBy(rhsTy) {
		b.Type = internal.VOID
		err_msg := "binary operator operants type mismatch: " + lhsTy.String() + " != " + rhsTy.String()
		errors = append(errors, context.NewLocalError(b.GetToken(), err_msg))
	} else {
		if resultTy, ok := internal.BinOpAllowType(b.op, lhsTy); !ok {
			b.Type = internal.VOID
			err_msg := "binary operator does not allow type: " + internal.BinOpString(b.op) + " " + lhsTy.String()
			errors = append(errors, context.NewLocalError(b.GetToken(), err_msg))
		} else {
			b.Type = resultTy
		}
	}

	return errors
}

func (u *UnaryExpr) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	errors = u.Expr.ResolveTypes(st, errors)
	exprTy := u.Expr.GetType()

	if resultTy, ok := internal.UnOpAllowType(u.op, exprTy); !ok {
		u.Type = internal.VOID
		err_msg := "unary operator does not allow type: " + internal.UnOpString(u.op) + " " + exprTy.String()
		errors = append(errors, context.NewLocalError(u.GetToken(), err_msg))
	} else {
		u.Type = resultTy
	}
	return errors
}

// ------------ Literal ------------

func (*IntLit) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (*BoolLit) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

func (*NilLit) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}

// ------------ Helpers ------------

func (b *Block) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	for _, stmt := range b.Stmts {
		errors = stmt.ResolveTypes(st, errors)
	}
	return errors
}

func (b *BinOpNode) ResolveTypes(st st.SymbolTable, errors []*context.LocalError) []*context.LocalError {
	return errors
}
