package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// Shutdown runs all shutdown hooks in reverse priority order.
// Collects all errors with errors.Join so every hook still runs.
// Concurrent Boot/Shutdown calls are serialized.
func (a *App) Shutdown() error {
	a.lifecycleMu.Lock()
	defer a.lifecycleMu.Unlock()

	var errs []error
	for _, fn := range a.hooks.sortedShutdown() {
		if err := fn(); err != nil {
			errs = append(errs, err)
		}
	}
	a.booted.Store(false)
	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("lifecycle: shutdown errors: %w", errors.Join(errs...))
}

// WaitForSignal blocks until SIGINT or SIGTERM, then calls Shutdown.
// Useful as the last line of main after Boot + starting the HTTP server.
func (a *App) WaitForSignal() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	return a.Shutdown()
}
