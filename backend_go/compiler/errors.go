package compiler

import "errors"

func ErrSyntax(msg string) error {
	return errors.New("syntax error: " + msg)
}

func ErrSemantic(msg string) error {
	return errors.New("semantic error: " + msg)
}
