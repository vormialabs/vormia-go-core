package events

// Listener is a struct-based event handler.
type Listener interface {
	Handle(payload interface{})
}

// ListenTo registers a Listener for event (adapter over Listen).
func (d *Dispatcher) ListenTo(event string, listener Listener) {
	if listener == nil {
		return
	}
	d.Listen(event, listener.Handle)
}
