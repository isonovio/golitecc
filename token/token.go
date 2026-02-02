package token

type Token struct {
	Line int // The line where this token was found
	Col  int // The column where this token was found
}

func NewToken(line, col int) *Token {
	return &Token{line, col}
}
