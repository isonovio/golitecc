package sa

import "errors"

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
	}
	panic(errors.New(*str + " is not a known type"))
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
