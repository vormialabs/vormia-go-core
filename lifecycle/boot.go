package lifecycle

import "fmt"

// Boot runs all boot hooks in priority order.
// Stops at the first error and returns it. Marks the app as booted on success.
// Concurrent Boot/Shutdown calls are serialized.
func (a *App) Boot() error {
	a.lifecycleMu.Lock()
	defer a.lifecycleMu.Unlock()

	if a.booted.Load() {
		return fmt.Errorf("lifecycle: app already booted")
	}

	for _, fn := range a.hooks.sortedBoot() {
		if err := fn(); err != nil {
			return fmt.Errorf("lifecycle: boot failed: %w", err)
		}
	}

	a.booted.Store(true)
	return nil
}
