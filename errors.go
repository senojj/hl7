package hl7

import (
	"errors"
)

var (
	ErrNotFound          error = errors.New("not found")
	ErrInvalidSyntax     error = errors.New("invalid syntax")
	ErrInvalidPath       error = errors.New("invalid path")
	ErrInvalidDelimiters error = errors.New("invalid delimiters")
	ErrInvalidMessage    error = errors.New("invalid message")
)
