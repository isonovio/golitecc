package llvm

import (
	"fmt"
	"strings"
)

type Value struct {
	ty  Type
	val string
}

func NewValue(ty Type, val string) *Value {
	return &Value{ty: ty, val: val}
}
func (v *Value) Type() Type {
	return v.ty
}
func (v *Value) Val() string {
	return v.val
}
func (v *Value) TypedVal() string {
	return fmt.Sprintf("%s %s", v.ty.ToLLVM(), v.val)
}
func (v *Value) IsRegister() bool {
	return strings.HasPrefix(v.val, "%_")
}
func (v *Value) IsGlobalVar() bool {
	return strings.HasPrefix(v.val, "@")
}
func (v *Value) GlobalVarToArm() string {
	return v.val[1:]
}
func ValueEqual(a, b *Value) bool {
	return a.ty == b.ty && a.val == b.val
}

// ------------ static string ------------

type StaticStr struct {
	ptr  *Value
	raw  *Value
	orig string
}

func NewStaticStr(id int, str string) *StaticStr {
	cstr, cstrLen := ToCString(str)
	rawTy := NewArrayType(I8, cstrLen)
	raw := NewValue(rawTy, cstr)

	ptrTy := NewPtrType(rawTy)
	ptrVal := fmt.Sprintf("@_str_%d", id)
	ptr := NewValue(ptrTy, ptrVal)

	return &StaticStr{ptr: ptr, raw: raw, orig: str}
}
func (s *StaticStr) CString() string {
	return s.raw.val
}
func (s *StaticStr) Declare() string {
	return fmt.Sprintf("%s = private unnamed_addr constant %s", s.ptr.Val(), s.raw.TypedVal())
}

// convert string to LLVM c string
// return c string and its length
// 1. replace '%d' with '%ld'
// 2. escape characters, e.g., \n -> \0A
// 3. append '\00'
func ToCString(s string) (string, int) {
	s = strings.ReplaceAll(s, "\\n", "\n")
	s = strings.ReplaceAll(s, "%d", "%ld")
	cstrLen := len(s) + 1

	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c > 0x7e || c == '"' || c == '\\' {
			fmt.Fprintf(&b, `\%02X`, c)
		} else {
			b.WriteByte(c)
		}
	}

	b.WriteString(`\00`)

	cstr := `c"` + b.String() + `"`
	return cstr, cstrLen
}
