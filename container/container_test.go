package container_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/vormialabs/vormia-go-core/v2/container"
)

func TestRegisterAndResolve(t *testing.T) {
	c := container.New()
	err := c.Register("greeter", func() interface{} {
		return "hello"
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	v, err := c.Resolve("greeter")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if v != "hello" {
		t.Fatalf("got %v, want hello", v)
	}
}

func TestSingletonCaching(t *testing.T) {
	c := container.New()
	var calls int32
	_ = c.Register("svc", func() interface{} {
		atomic.AddInt32(&calls, 1)
		return &struct{}{}
	})

	a, _ := c.Resolve("svc")
	b, _ := c.Resolve("svc")
	if a != b {
		t.Fatal("singleton should return same instance")
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("factory called %d times, want 1", calls)
	}
}

func TestTransient(t *testing.T) {
	c := container.New()
	var calls int32
	_ = c.RegisterTransient("svc", func() interface{} {
		atomic.AddInt32(&calls, 1)
		return &struct{ n int32 }{n: atomic.LoadInt32(&calls)}
	})

	a, _ := c.Resolve("svc")
	b, _ := c.Resolve("svc")
	if a == b {
		t.Fatal("transient should return different instances")
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("factory called %d times, want 2", calls)
	}
}

func TestResolveMissing(t *testing.T) {
	c := container.New()
	_, err := c.Resolve("missing")
	if err == nil {
		t.Fatal("expected error for missing service")
	}
	if _, ok := err.(*container.ErrNotFound); !ok {
		t.Fatalf("want ErrNotFound, got %T", err)
	}
}

func TestGetDefault(t *testing.T) {
	c := container.New()
	v := c.Get("missing", "fallback")
	if v != "fallback" {
		t.Fatalf("got %v, want fallback", v)
	}
}

func TestHas(t *testing.T) {
	c := container.New()
	if c.Has("x") {
		t.Fatal("empty container should not have x")
	}
	_ = c.Register("x", func() interface{} { return 1 })
	if !c.Has("x") {
		t.Fatal("expected Has(x) true")
	}
}

func TestRegisterValidation(t *testing.T) {
	c := container.New()
	if err := c.Register("", func() interface{} { return 1 }); err == nil {
		t.Fatal("empty name should error")
	}
	if err := c.Register("x", nil); err == nil {
		t.Fatal("nil factory should error")
	}
}

func TestConcurrentResolve(t *testing.T) {
	c := container.New()
	var calls int32
	_ = c.Register("svc", func() interface{} {
		atomic.AddInt32(&calls, 1)
		return "ok"
	})

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := c.Resolve("svc")
			if err != nil || v != "ok" {
				t.Errorf("Resolve failed: %v %v", v, err)
			}
		}()
	}
	wg.Wait()
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("factory called %d times, want 1", calls)
	}
}

type testProvider struct {
	registered bool
	booted     bool
}

func (p *testProvider) Register(c *container.Container) error {
	p.registered = true
	return c.Register("fromProvider", func() interface{} { return 42 })
}

func (p *testProvider) Boot(c *container.Container) error {
	p.booted = true
	return nil
}

func TestRegisterProviders(t *testing.T) {
	c := container.New()
	p := &testProvider{}
	if err := container.RegisterProviders(c, p); err != nil {
		t.Fatalf("RegisterProviders: %v", err)
	}
	if !p.registered || !p.booted {
		t.Fatal("provider Register/Boot not called")
	}
	v, err := c.Resolve("fromProvider")
	if err != nil || v != 42 {
		t.Fatalf("got %v %v", v, err)
	}
}
