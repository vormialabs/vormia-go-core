package errors

import (
	stderrors "errors"
	"fmt"
)

// New creates a plain error with the given message (stdlib passthrough).
func New(text string) error {
	return stderrors.New(text)
}

// Wrap annotates err with a message. Returns nil if err is nil.
func Wrap(err error, message string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}

// Wrapf annotates err with a formatted message. Returns nil if err is nil.
func Wrapf(err error, format string, args ...interface{}) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), err)
}

// Is reports whether err matches target (stdlib passthrough).
func Is(err, target error) bool {
	return stderrors.Is(err, target)
}

// As finds the first error in err's chain matching target (stdlib passthrough).
func As(err error, target interface{}) bool {
	return stderrors.As(err, target)
}

// Join combines multiple errors (stdlib passthrough).
func Join(errs ...error) error {
	return stderrors.Join(errs...)
}

// Unwrap returns the result of calling Unwrap on err if possible.
func Unwrap(err error) error {
	return stderrors.Unwrap(err)
}
