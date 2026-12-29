package model

import "errors"

// Domain errors. Repositories return them; handlers turn them into status codes.
var (
	ErrShowNotFound = errors.New("show not found")
)
