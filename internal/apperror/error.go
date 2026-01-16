package apperror

import "errors"

var (
	ErrNotFound    = errors.New("Not Found")
	ErrUnauthorize = errors.New("Unauthorize")
	ErrForbidden   = errors.New("Forbidden")
	ErrBadRequest  = errors.New("Bad Request")
)
