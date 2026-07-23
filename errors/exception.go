package errors

import "fmt"

// Exception is a rich error with a code, message, optional cause, and context map.
type Exception struct {
	Message string
	Code    string
	Cause   error
	Context map[string]interface{}
}

// NewException creates an Exception with message and code.
func NewException(message, code string) *Exception {
	return &Exception{
		Message: message,
		Code:    code,
		Context: make(map[string]interface{}),
	}
}

// Error implements the error interface.
func (e *Exception) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s [%s]: %v", e.Message, e.Code, e.Cause)
	}
	if e.Code != "" {
		return fmt.Sprintf("%s [%s]", e.Message, e.Code)
	}
	return e.Message
}

// Unwrap returns the wrapped cause for errors.Is / errors.As.
func (e *Exception) Unwrap() error {
	return e.Cause
}

// WithCause attaches a cause and returns the Exception for chaining.
func (e *Exception) WithCause(err error) *Exception {
	e.Cause = err
	return e
}

// WithContext merges key/value pairs into the Exception context.
func (e *Exception) WithContext(ctx map[string]interface{}) *Exception {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	for k, v := range ctx {
		e.Context[k] = v
	}
	return e
}

// With sets a single context key and returns the Exception for chaining.
func (e *Exception) With(key string, value interface{}) *Exception {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}
