package lifecycle

import "fmt"

// Boot runs all boot hooks in priority order.
// Stops at the first error and returns it. Marks the app as booted on success.
func (a *App) Boot() error {
	if a.booted {
		return fmt.Errorf("lifecycle: app already booted")
	}

	for _, fn := range a.hooks.sortedBoot() {
		if err := fn(); err != nil {
			return fmt.Errorf("lifecycle: boot failed: %w", err)
		}
	}

	a.booted = true
	return nil
}
