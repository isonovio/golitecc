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
	init := d.v.ty.(*Ptr).Deref().Default()
	return fmt.Sprintf("%s = common global %s", d.v.Val(), TypedVal(init))
}
