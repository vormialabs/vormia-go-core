package container

import (
	"fmt"
	"sync"
)

// ServiceContainer is the public DI contract used across the Vormia ecosystem.
type ServiceContainer interface {
	Register(name string, factory func() interface{}) error
	Resolve(name string) (interface{}, error)
	Get(name string, defaultValue interface{}) interface{}
}

// binding holds a factory and its cached singleton instance.
type binding struct {
	factory   func() interface{}
	instance  interface{}
	singleton bool
	resolved  bool
	// inflight is non-nil while a goroutine is running this singleton's
	// factory; it is closed when that resolution finishes (guarded by
	// Container.mu).
	inflight chan struct{}
}

// Container is a thread-safe dependency injection container.
// Services registered with Register are singletons (factory runs once).
// Services registered with RegisterTransient are created on every Resolve.
type Container struct {
	mu       sync.RWMutex
	bindings map[string]*binding
	// resolving tracks (service, goroutine) pairs currently being resolved,
	// for per-goroutine cycle detection.
	resolving map[resKey]bool
}

// New creates an empty Container.
func New() *Container {
	return &Container{
		bindings:  make(map[string]*binding),
		resolving: make(map[resKey]bool),
	}
}

// Register binds a singleton factory under name.
// The factory is called once on first Resolve; subsequent resolves return the same instance.
func (c *Container) Register(name string, factory func() interface{}) error {
	if name == "" {
		return fmt.Errorf("container: service name must not be empty")
	}
	if factory == nil {
		return fmt.Errorf("container: factory for %q must not be nil", name)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.bindings[name] = &binding{
		factory:   factory,
		singleton: true,
	}
	return nil
}

// RegisterTransient binds a factory that runs on every Resolve.
func (c *Container) RegisterTransient(name string, factory func() interface{}) error {
	if name == "" {
		return fmt.Errorf("container: service name must not be empty")
	}
	if factory == nil {
		return fmt.Errorf("container: factory for %q must not be nil", name)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.bindings[name] = &binding{
		factory:   factory,
		singleton: false,
	}
	return nil
}

// Resolve returns the service bound to name, or an error if it is missing / cyclic.
func (c *Container) Resolve(name string) (interface{}, error) {
	return c.resolve(name)
}

// Get returns the service bound to name, or defaultValue when Resolve fails.
func (c *Container) Get(name string, defaultValue interface{}) interface{} {
	v, err := c.Resolve(name)
	if err != nil {
		return defaultValue
	}
	return v
}

// Has reports whether a binding exists for name.
func (c *Container) Has(name string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.bindings[name]
	return ok
}
