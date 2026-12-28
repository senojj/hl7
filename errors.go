package hl7

import (
	"errors"
)

var (
	ErrNotFound          error = errors.New("not found")
	ErrInvalidSyntax     error = errors.New("invalid syntax")
	ErrInvalidLocation   error = errors.New("invalid location")
	ErrInvalidDelimiters error = errors.New("invalid delimiters")
	ErrInvalidMessage    error = errors.New("invalid message")
)
