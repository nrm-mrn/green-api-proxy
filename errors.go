package main

import "errors"

var (
	ErrInvalidData      = errors.New("invalid data")
	ErrMethodNotAllowed = errors.New("method not allowed")
)
