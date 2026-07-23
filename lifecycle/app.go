package lifecycle

import (
	"sync"
	"sync/atomic"

	"github.com/vormialabs/vormia-go-core/config"
	"github.com/vormialabs/vormia-go-core/container"
	"github.com/vormialabs/vormia-go-core/logger"
)

// App owns the application container and ordered boot/shutdown hooks.
type App struct {
	container *container.Container
	config    *config.Config
	logger    logger.Logger
	hooks     *hookRegistry
	// lifecycleMu serializes Boot and Shutdown.
	lifecycleMu sync.Mutex
	booted      atomic.Bool
}

// NewApp creates an App with a fresh container, empty config, and stdout logger.
func NewApp() *App {
	return &App{
		container: container.New(),
		config:    config.New(),
		logger:    logger.NewStdoutLogger(),
		hooks:     newHookRegistry(),
	}
}

// Container returns the DI container.
func (a *App) Container() *container.Container {
	return a.container
}

// Config returns the configuration store.
func (a *App) Config() *config.Config {
	return a.config
}

// Logger returns the application logger.
func (a *App) Logger() logger.Logger {
	return a.logger
}

// SetLogger replaces the application logger.
func (a *App) SetLogger(l logger.Logger) {
	if l != nil {
		a.logger = l
	}
}

// SetConfig replaces the configuration store.
func (a *App) SetConfig(c *config.Config) {
	if c != nil {
		a.config = c
	}
}

// Booted reports whether Boot has successfully completed. Safe to call from
// any goroutine.
func (a *App) Booted() bool {
	return a.booted.Load()
}
