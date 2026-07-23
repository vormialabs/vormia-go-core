package events_test

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/vormialabs/vormia-go-core/v2/events"
)

func TestListenAndDispatch(t *testing.T) {
	d := events.NewDispatcher()
	var got interface{}
	d.Listen("user.created", func(payload interface{}) {
		got = payload
	})
	d.Dispatch("user.created", map[string]string{"id": "1"})
	m, ok := got.(map[string]string)
	if !ok || m["id"] != "1" {
		t.Fatalf("payload = %#v", got)
	}
}

func TestDispatchOrder(t *testing.T) {
	d := events.NewDispatcher()
	var order []int
	d.Listen("e", func(interface{}) { order = append(order, 1) })
	d.Listen("e", func(interface{}) { order = append(order, 2) })
	d.Listen("e", func(interface{}) { order = append(order, 3) })
	d.Dispatch("e", nil)
	if len(order) != 3 || order[0] != 1 || order[1] != 2 || order[2] != 3 {
		t.Fatalf("order = %v", order)
	}
}

type countingListener struct {
	n *int32
}

func (l countingListener) Handle(payload interface{}) {
	atomic.AddInt32(l.n, 1)
}

func TestListenTo(t *testing.T) {
	d := events.NewDispatcher()
	var n int32
	d.ListenTo("e", countingListener{n: &n})
	d.Dispatch("e", nil)
	if atomic.LoadInt32(&n) != 1 {
		t.Fatal("listener not called")
	}
}

func TestDispatchAsync(t *testing.T) {
	d := events.NewDispatcher()
	var n int32
	d.Listen("e", func(interface{}) {
		time.Sleep(20 * time.Millisecond)
		atomic.AddInt32(&n, 1)
	})
	d.Listen("e", func(interface{}) {
		atomic.AddInt32(&n, 1)
	})
	// Panic should be recovered.
	d.Listen("e", func(interface{}) {
		panic("boom")
	})

	w := d.DispatchAsync("e", nil)
	w.Wait()
	if atomic.LoadInt32(&n) != 2 {
		t.Fatalf("n=%d want 2", n)
	}
}

func TestForgetAndHasListeners(t *testing.T) {
	d := events.NewDispatcher()
	d.Listen("e", func(interface{}) {})
	if !d.HasListeners("e") {
		t.Fatal("expected listeners")
	}
	d.Forget("e")
	if d.HasListeners("e") {
		t.Fatal("expected none")
	}
}
