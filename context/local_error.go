package context

import "golite/token"

type LocalError struct {
	Tok *token.Token
	Msg string
}

func NewLocalError(tok *token.Token, msg string) *LocalError {
	return &LocalError{tok, msg}
}
