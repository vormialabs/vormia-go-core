package events

import "sync"

// Waiter is returned by DispatchAsync so callers can wait for listeners to finish.
type Waiter struct {
	wg sync.WaitGroup
}

// Wait blocks until all async listeners for the dispatch have completed.
func (w *Waiter) Wait() {
	w.wg.Wait()
}

// DispatchAsync fires listeners for event in separate goroutines.
// Panics inside listeners are recovered so one bad listener cannot kill
// others; register a handler with OnPanic to observe them.
// Returns a Waiter; call Wait() if you need to block until done.
func (d *Dispatcher) DispatchAsync(event string, payload interface{}) *Waiter {
	d.mu.RLock()
	cbs := append([]func(payload interface{}){}, d.listeners[event]...)
	ph := d.panicHandler
	d.mu.RUnlock()

	w := &Waiter{}
	w.wg.Add(len(cbs))
	for _, cb := range cbs {
		cb := cb
		go func() {
			defer w.wg.Done()
			defer func() {
				if r := recover(); r != nil && ph != nil {
					ph(event, r)
				}
			}()
			cb(payload)
		}()
	}
	return w
}
