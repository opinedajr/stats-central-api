package methods

import (
	"errors"
	"fmt"
)

var (
	ErrMethodNotFound    = errors.New("methods: method not found")
	ErrDatabaseError     = errors.New("methods: database error")
	ErrInvalidMethodType = errors.New("methods: invalid method type")
)

func WrapError(err error, message string) error {
	return fmt.Errorf("%s: %w", message, err)
}
