package service

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrUnknownError = errors.New("unknown error")
	ErrDuplicate    = errors.New("already exists")
	ErrForbidden    = errors.New("acces forbidden")
	ErrBadRequest   = errors.New("bad request")
)
