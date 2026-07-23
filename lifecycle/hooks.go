package lifecycle

import (
	"sort"
	"sync"
)

// HookFunc is a boot or shutdown callback. Return an error to abort Boot.
type HookFunc func() error

type hook struct {
	fn       HookFunc
	priority int
	order    int // insertion order for stable sorting
}

type hookRegistry struct {
	mu         sync.Mutex
	boot       []hook
	shutdown   []hook
	nextOrder  int
}

func newHookRegistry() *hookRegistry {
	return &hookRegistry{}
}

func (r *hookRegistry) addBoot(fn HookFunc, priority int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.boot = append(r.boot, hook{fn: fn, priority: priority, order: r.nextOrder})
	r.nextOrder++
}

func (r *hookRegistry) addShutdown(fn HookFunc, priority int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.shutdown = append(r.shutdown, hook{fn: fn, priority: priority, order: r.nextOrder})
	r.nextOrder++
}

// sortedBoot returns boot hooks sorted by priority ascending, then insertion order.
func (r *hookRegistry) sortedBoot() []HookFunc {
	r.mu.Lock()
	defer r.mu.Unlock()
	hooks := append([]hook{}, r.boot...)
	sort.SliceStable(hooks, func(i, j int) bool {
		if hooks[i].priority != hooks[j].priority {
			return hooks[i].priority < hooks[j].priority
		}
		return hooks[i].order < hooks[j].order
	})
	out := make([]HookFunc, len(hooks))
	for i, h := range hooks {
		out[i] = h.fn
	}
	return out
}

// sortedShutdown returns shutdown hooks sorted by priority descending
// (reverse of boot), then reverse insertion order within the same priority.
func (r *hookRegistry) sortedShutdown() []HookFunc {
	r.mu.Lock()
	defer r.mu.Unlock()
	hooks := append([]hook{}, r.shutdown...)
	sort.SliceStable(hooks, func(i, j int) bool {
		if hooks[i].priority != hooks[j].priority {
			return hooks[i].priority > hooks[j].priority
		}
		return hooks[i].order > hooks[j].order
	})
	out := make([]HookFunc, len(hooks))
	for i, h := range hooks {
		out[i] = h.fn
	}
	return out
}

// OnBoot registers a boot hook at default priority 0.
func (a *App) OnBoot(fn HookFunc) {
	a.hooks.addBoot(fn, 0)
}

// OnBootWithPriority registers a boot hook. Lower priority runs first.
func (a *App) OnBootWithPriority(priority int, fn HookFunc) {
	a.hooks.addBoot(fn, priority)
}

// OnShutdown registers a shutdown hook at default priority 0.
func (a *App) OnShutdown(fn HookFunc) {
	a.hooks.addShutdown(fn, 0)
}

// OnShutdownWithPriority registers a shutdown hook. Higher priority runs first
// (reverse of boot order).
func (a *App) OnShutdownWithPriority(priority int, fn HookFunc) {
	a.hooks.addShutdown(fn, priority)
}
