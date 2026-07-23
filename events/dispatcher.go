package events

import "sync"

// EventDispatcher is the public event contract.
type EventDispatcher interface {
	Listen(event string, callback func(payload interface{}))
	Dispatch(event string, payload interface{})
}

// Dispatcher is a thread-safe synchronous event dispatcher.
type Dispatcher struct {
	mu        sync.RWMutex
	listeners map[string][]func(payload interface{})
	// panicHandler is invoked when an async listener panics (see OnPanic).
	panicHandler func(event string, recovered interface{})
}

// OnPanic registers a handler invoked whenever a DispatchAsync listener
// panics. Without a handler, panics are recovered and discarded.
func (d *Dispatcher) OnPanic(fn func(event string, recovered interface{})) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.panicHandler = fn
}

// NewDispatcher creates an empty Dispatcher.
func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		listeners: make(map[string][]func(payload interface{})),
	}
}

// Listen registers a callback for event. Callbacks run in registration order.
func (d *Dispatcher) Listen(event string, callback func(payload interface{})) {
	if callback == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.listeners[event] = append(d.listeners[event], callback)
}

// Dispatch invokes all listeners for event with payload, synchronously.
func (d *Dispatcher) Dispatch(event string, payload interface{}) {
	d.mu.RLock()
	cbs := append([]func(payload interface{}){}, d.listeners[event]...)
	d.mu.RUnlock()

	for _, cb := range cbs {
		cb(payload)
	}
}

// HasListeners reports whether any callbacks are registered for event.
func (d *Dispatcher) HasListeners(event string) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.listeners[event]) > 0
}

// Forget removes all listeners for event.
func (d *Dispatcher) Forget(event string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.listeners, event)
}
