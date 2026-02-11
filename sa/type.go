package sa

import (
	"fmt"
	"golite/ast"
	"golite/context"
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
	switch decl.Ty.String() {
	case _INT_TYPE_STR:
		return intTypeSingelton
	case _BOOL_TYPE_STR:
		return boolTypeSingelton
	default:
		obj, ok := typeDeclarations[decl.Ty.String()]
		if ok {
			return obj
		}
		msg := fmt.Sprintf("Type '%s' has not been declared", decl.Ty)
		errors = append(errors, &context.CompilerError{decl.Line, decl.Col, msg, context.NAME_CHECK})
		return nil
	}
}

func ResolveFieldDeclType(decl *ast.FieldDecl, errors []*context.CompilerError) Type {
	switch decl.Ty.String() {
	case _INT_TYPE_STR:
		return intTypeSingelton
	case _BOOL_TYPE_STR:
		return boolTypeSingelton
	default:
		obj, ok := typeDeclarations[decl.Ty.String()]
		if ok {
			return obj
		}
		msg := fmt.Sprintf("Type '%s' has not been declared", decl.String())
		errors = append(errors, &context.CompilerError{decl.Line, decl.Col, msg, context.NAME_CHECK})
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
