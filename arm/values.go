package arm

import "fmt"

func Literal(v int) string {
	return fmt.Sprintf("#%d", v)
}

func MemLocale(r Register, offset int) string {
	if offset == 0 {
		return fmt.Sprintf("[%s]", r)
	} else {
		return fmt.Sprintf("[%s, %s]", r, Literal(offset*8))
	}
}

func Lo12(v string) string {
	return fmt.Sprintf(":lo12:%s", v)
}
