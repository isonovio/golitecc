package sa

import (
	"fmt"
	"golite/ast"
	"golite/context"
	"golite/token"
)

const _INT_TYPE_STR string = "int"
const _BOOL_TYPE_STR string = "bool"

type Type interface {
	String() string
}

func StringToType(str *string) Type {
	switch *str {
	case _INT_TYPE_STR:
		return intTypeSingelton
	case _BOOL_TYPE_STR:
		return boolTypeSingelton
	default:
		obj, ok := typeDeclarations[*str]
		if ok {
			return obj
		}
		typeDeclarations[*str] = &UserType{*str}
		return typeDeclarations[*str]
	}
}

func ResolveVarDeclType(decl *ast.VarDecl, errors []*context.CompilerError) Type {
	return resolveDeclType(decl.Ty.String(), errors, decl.Token)
}

func ResolveFieldDeclType(decl *ast.FieldDecl, errors []*context.CompilerError) Type {
	return resolveDeclType(decl.Ty.String(), errors, decl.Token)
}

func resolveDeclType(ty string, errors []*context.CompilerError, to *token.Token) Type {
	switch ty {
	case _INT_TYPE_STR:
		return intTypeSingelton
	case _BOOL_TYPE_STR:
		return boolTypeSingelton
	default:
		obj, ok := typeDeclarations[ty]
		if ok {
			return obj
		}
		msg := fmt.Sprintf("type '%s' has not been declared", ty)
		errors = append(errors, &context.CompilerError{to.Line, to.Col, msg, context.NAME_CHECK})
		return nil
	}
}

// +====================+
// |   Implementation   |
// +====================+

type UserType struct {
	id string
}

func (userType *UserType) String() string {
	return userType.id
}

type IntType struct{}

func (intType *IntType) String() string {
	return _INT_TYPE_STR
}

type BoolType struct{}

func (boolType *BoolType) String() string {
	return _BOOL_TYPE_STR
}

var intTypeSingelton *IntType
var boolTypeSingelton *BoolType
var typeDeclarations map[string]*UserType

func init() {
	intTypeSingelton = &IntType{}
	boolTypeSingelton = &BoolType{}
	typeDeclarations = make(map[string]*UserType)
}
