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
	}
	panic(errors.New(*str + " is not a known type"))
}

// +====================+
// |   Implementation   |
// +====================+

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

func init() {
	intTypeSingelton = &IntType{}
	boolTypeSingelton = &BoolType{}
}
