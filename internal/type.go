package internal

import (
	"fmt"
)

const _INT_TYPE_STR string = "int"
const _BOOL_TYPE_STR string = "bool"

type Type interface {
	fmt.Stringer
	isType()
}

func (boolType *BoolType) String() string {
	return _BOOL_TYPE_STR
}
func (ty *BoolType) isType() {}

type IntType struct{}

func (intType *IntType) String() string {
	return _INT_TYPE_STR
}
func (ty *IntType) isType() {}

type StructType struct {
	Id string
}

func NewStructType(id string) *StructType {
	return &StructType{id}
}
func (structType *StructType) String() string {
	return "*" + structType.Id
}
func (ty *StructType) isType() {}

type BoolType struct{}

var INT = &IntType{}
var BOOL = &BoolType{}
var StructDecls = make(map[string]*StructType)

func GetStructType(id string) *StructType {
	if ty, ok := StructDecls[id]; ok {
		return ty
	}
	ty := NewStructType(id)
	StructDecls[id] = ty
	return ty
}

// func StringToType(str *string) Type {
// 	switch *str {
// 	case _INT_TYPE_STR:
// 		return intTypeSingelton
// 	case _BOOL_TYPE_STR:
// 		return boolTypeSingelton
// 	default:
// 		obj, ok := typeDeclarations[*str]
// 		if ok {
// 			return obj
// 		}
// 		typeDeclarations[*str] = &UserType{*str}
// 		return typeDeclarations[*str]
// 	}
// }

// func ResolveVarDeclType(decl *ast.VarDecl, errors []*context.CompilerError) Type {
// 	return resolveDeclType(decl.Ty.String(), errors, decl.Token)
// }

// func ResolveFieldDeclType(decl *ast.FieldDecl, errors []*context.CompilerError) Type {
// 	return resolveDeclType(decl.Ty.String(), errors, decl.Token)
// }

// func resolveDeclType(ty string, errors []*context.CompilerError, to *token.Token) Type {
// 	switch ty {
// 	case _INT_TYPE_STR:
// 		return intTypeSingelton
// 	case _BOOL_TYPE_STR:
// 		return boolTypeSingelton
// 	default:
// 		obj, ok := typeDeclarations[ty]
// 		if ok {
// 			return obj
// 		}
// 		msg := fmt.Sprintf("type '%s' has not been declared", ty)
// 		errors = append(errors, &context.CompilerError{to.Line, to.Col, msg, context.NAME_CHECK})
// 		return nil
// 	}
// }
