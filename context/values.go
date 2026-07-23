package context

import (
	stdctx "context"
	"sync"
)

// bagKey is the private key used to attach a ValueBag to a context.
type bagKey struct{}

// ValueBag is a mutable, mutex-guarded key/value store for request-scoped data.
// Attach it once with WithBag, then Set/Get from middleware and handlers.
type ValueBag struct {
	mu   sync.RWMutex
	data map[string]interface{}
}

// NewValueBag creates an empty ValueBag.
func NewValueBag() *ValueBag {
	return &ValueBag{
		data: make(map[string]interface{}),
	}
}

// Set stores value under key.
func (b *ValueBag) Set(key string, value interface{}) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data[key] = value
}

// Get returns the value for key, or nil if missing.
func (b *ValueBag) Get(key string) interface{} {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.data[key]
}

// GetString returns key as a string, or def when missing.
func (b *ValueBag) GetString(key, def string) string {
	v := b.Get(key)
	if v == nil {
		return def
	}
	if s, ok := v.(string); ok {
		return s
	}
	return def
}

// Delete removes key from the bag.
func (b *ValueBag) Delete(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.data, key)
}

// WithBag attaches bag to parent and returns the child context.
func WithBag(parent stdctx.Context, bag *ValueBag) stdctx.Context {
	return stdctx.WithValue(parent, bagKey{}, bag)
}

// BagFrom retrieves the ValueBag from ctx, or nil if none was attached.
func BagFrom(ctx stdctx.Context) *ValueBag {
	v, _ := ctx.Value(bagKey{}).(*ValueBag)
	return v
}
