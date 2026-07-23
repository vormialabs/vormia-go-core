package container

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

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

// resKey identifies one goroutine resolving one service. Cycle detection is
// per-goroutine: goroutine A resolving "db" must not block goroutine B from
// resolving "db" concurrently, but "db" -> "db" within the same goroutine is
// a cycle.
type resKey struct {
	name string
	gid  uint64
}

// goid returns the current goroutine's ID by parsing the stack header
// ("goroutine 123 [running]:"). Dependency-free and only used on the
// slow path (unresolved bindings).
func goid() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	s := strings.TrimPrefix(string(buf[:n]), "goroutine ")
	if i := strings.IndexByte(s, ' '); i > 0 {
		if id, err := strconv.ParseUint(s[:i], 10, 64); err == nil {
			return id
		}
	}
	return 0
}

// resolve is the internal resolution path with cycle detection and singleton caching.
//
// Concurrency contract:
//   - Concurrent Resolve calls for the same singleton run the factory once;
//     the losers wait for the winner and receive the cached instance.
//   - A factory that panics leaves the container clean: the panic propagates
//     to the caller and the service can be resolved again afterwards.
//   - Cycles are detected per goroutine (a factory that — directly or through
//     other factories — resolves its own service on the same goroutine).
//     A factory that spawns a goroutine which resolves back into itself will
//     deadlock instead; do not do that.
func (c *Container) resolve(name string) (interface{}, error) {
	gid := goid()

	for {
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

		key := resKey{name: name, gid: gid}
		if c.resolving[key] {
			c.mu.Unlock()
			return nil, &ErrCyclicDependency{Name: name}
		}

		// Another goroutine is already running this singleton's factory —
		// wait for it to finish, then retry (it will either have cached the
		// instance, or panicked / been replaced, in which case we start over).
		if b.singleton && b.inflight != nil {
			ch := b.inflight
			c.mu.Unlock()
			<-ch
			continue
		}

		// Claim the resolution.
		c.resolving[key] = true
		var ch chan struct{}
		if b.singleton {
			ch = make(chan struct{})
			b.inflight = ch
		}
		factory := b.factory
		singleton := b.singleton
		c.mu.Unlock()

		var instance interface{}
		completed := false
		func() {
			// Clean up on panic so the binding is not poisoned, then let the
			// panic propagate to the caller.
			defer func() {
				if completed {
					return
				}
				c.mu.Lock()
				delete(c.resolving, key)
				if singleton {
					b.inflight = nil
					close(ch)
				}
				c.mu.Unlock()
			}()
			instance = factory()
			completed = true
		}()

		// Success path: cache (for singletons) and release waiters atomically.
		c.mu.Lock()
		delete(c.resolving, key)
		current, exists := c.bindings[name]
		if singleton {
			// Only cache into the binding we resolved; if Register replaced it
			// while the factory ran, the new binding keeps its own factory.
			if exists && current == b {
				b.instance = instance
				b.resolved = true
			}
			b.inflight = nil
			close(ch)
		}
		c.mu.Unlock()

		return instance, nil
	}
}
