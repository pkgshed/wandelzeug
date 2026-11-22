// Package usage marks errors in how the command line was used, which make
// wlz exit with status 2 instead of 1.
package usage

import (
	"errors"
	"fmt"
)

// Error is a mistake in the options or arguments of a command.
type Error struct {
	message string
}

func (e *Error) Error() string {
	return e.message
}

// Errorf formats a usage error.
func Errorf(format string, args ...any) error {
	return &Error{message: fmt.Sprintf(format, args...)}
}

// Is reports whether an error, or one that it wraps, is a usage error.
func Is(err error) bool {
	var usageError *Error
	return errors.As(err, &usageError)
}
