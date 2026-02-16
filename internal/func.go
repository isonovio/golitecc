package internal

type Func struct {
	Id string
}

func NewFunc(id string) *Func {
	return &Func{
		Id: id,
	}
}
