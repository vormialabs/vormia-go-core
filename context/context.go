package context

import (
	stdctx "context"
)

// Key is a typed context key to avoid collisions with other packages.
type Key string

// WithValue returns a child context carrying key/value.
// Thin wrapper over stdlib context.WithValue using our typed Key.
func WithValue(parent stdctx.Context, key Key, val interface{}) stdctx.Context {
	return stdctx.WithValue(parent, key, val)
}

// Value retrieves the value for key from ctx, or nil if absent.
func Value(ctx stdctx.Context, key Key) interface{} {
	return ctx.Value(key)
}

// Background returns a non-nil, empty context (stdlib passthrough).
func Background() stdctx.Context {
	return stdctx.Background()
}

// TODO returns a non-nil, empty context (stdlib passthrough).
func TODO() stdctx.Context {
	return stdctx.TODO()
}
