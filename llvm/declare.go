package llvm

import (
	"fmt"
	"strings"
)

// ------------ clause: define struct ------------

type DefStruct struct {
	s *StructType
}

func (d *DefStruct) ToLLVM() string {
	fields := make([]string, len(d.s.fields))
	for i, field := range d.s.fields {
		fields[i] = field.ToLLVM()
	}
	return fmt.Sprintf("%s = type {%s}", d.s.ToLLVM(), strings.Join(fields, ", "))
}

// ------------ clause: declare global var ------------

type DeclGlobalVar struct {
	v *GlobalVar
}

func (d *DeclGlobalVar) ToLLVM() string {
	init := NewTyped(d.v.ptr.Deref().Default())
	return fmt.Sprintf("%s = common global %s", d.v.ToLLVM(), init.ToLLVM())
}

// ------------ clause: declare static string ------------

type DeclStaticStr struct {
	s *StaticStr
}

func (d *DeclStaticStr) ToLLVM() string {
	return fmt.Sprintf("%s = private unnamed_addr constant [%d x %s] %s", d.s.ToLLVM(), d.s.len, I8.ToLLVM(), d.s.cstr)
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
