package httpErrors

import "errors"

var (
	ErrBadRequest    = errors.New("Bad Request")
	ErrForbidden     = errors.New("Forbidden")
	ErrNotFound      = errors.New("Not Found")
	ErrInvalidGender = errors.New("Invalid Gender")
)
