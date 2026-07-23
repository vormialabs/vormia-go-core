package container

import "fmt"

// ErrNotFound is returned when a service name has no binding.
type ErrNotFound struct {
	Name string
}

func (e *ErrNotFound) Error() string {
	return fmt.Sprintf("container: service %q not found", e.Name)
}

// ErrCyclicDependency is returned when resolving a service would recurse into itself.
type ErrCyclicDependency struct {
	Name string
}

func (e *ErrCyclicDependency) Error() string {
	return fmt.Sprintf("container: cyclic dependency detected while resolving %q", e.Name)
}

// resolve is the internal resolution path with cycle detection and singleton caching.
func (c *Container) resolve(name string) (interface{}, error) {
	c.mu.Lock()

	b, ok := c.bindings[name]
	if !ok {
		c.mu.Unlock()
		return nil, &ErrNotFound{Name: name}
	}

	// Already-resolved singleton — return cached instance.
	if b.singleton && b.resolved {
		instance := b.instance
		c.mu.Unlock()
		return instance, nil
	}

	if c.resolving[name] {
		c.mu.Unlock()
		return nil, &ErrCyclicDependency{Name: name}
	}

	c.resolving[name] = true
	factory := b.factory
	singleton := b.singleton

	// Release the lock while the factory runs so nested Resolve calls work.
	c.mu.Unlock()

	instance := factory()

	c.mu.Lock()
	delete(c.resolving, name)

	// Re-fetch binding in case it was replaced while unlocked.
	b, ok = c.bindings[name]
	if !ok {
		c.mu.Unlock()
		return nil, &ErrNotFound{Name: name}
	}

	if singleton {
		// Another goroutine may have resolved first — prefer the first winner.
		if b.resolved {
			cached := b.instance
			c.mu.Unlock()
			return cached, nil
		}
		b.instance = instance
		b.resolved = true
	}

	c.mu.Unlock()
	return instance, nil
}
