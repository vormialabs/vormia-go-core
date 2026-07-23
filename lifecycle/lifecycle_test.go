package lifecycle_test

import (
	"errors"
	"testing"

	"github.com/vormialabs/vormia-go-core/v2/lifecycle"
	"github.com/vormialabs/vormia-go-core/v2/logger"
)

func TestBootAndShutdownOrder(t *testing.T) {
	app := lifecycle.NewApp()
	var order []string

	app.OnBoot(func() error {
		order = append(order, "boot1")
		return nil
	})
	app.OnBoot(func() error {
		order = append(order, "boot2")
		return nil
	})
	app.OnShutdown(func() error {
		order = append(order, "shut1")
		return nil
	})
	app.OnShutdown(func() error {
		order = append(order, "shut2")
		return nil
	})

	if err := app.Boot(); err != nil {
		t.Fatal(err)
	}
	if !app.Booted() {
		t.Fatal("should be booted")
	}
	if err := app.Shutdown(); err != nil {
		t.Fatal(err)
	}

	// Shutdown runs in reverse registration order at same priority.
	want := []string{"boot1", "boot2", "shut2", "shut1"}
	if len(order) != len(want) {
		t.Fatalf("order=%v want=%v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order=%v want=%v", order, want)
		}
	}
}

func TestBootPriority(t *testing.T) {
	app := lifecycle.NewApp()
	var order []string
	app.OnBootWithPriority(10, func() error {
		order = append(order, "late")
		return nil
	})
	app.OnBootWithPriority(1, func() error {
		order = append(order, "early")
		return nil
	})
	_ = app.Boot()
	if order[0] != "early" || order[1] != "late" {
		t.Fatalf("order=%v", order)
	}
}

func TestBootStopsOnError(t *testing.T) {
	app := lifecycle.NewApp()
	var ran bool
	app.OnBoot(func() error { return errors.New("fail") })
	app.OnBoot(func() error { ran = true; return nil })
	err := app.Boot()
	if err == nil {
		t.Fatal("expected error")
	}
	if ran {
		t.Fatal("second boot hook should not run")
	}
	if app.Booted() {
		t.Fatal("should not be marked booted")
	}
}

func TestShutdownCollectsErrors(t *testing.T) {
	app := lifecycle.NewApp()
	app.OnShutdown(func() error { return errors.New("a") })
	app.OnShutdown(func() error { return errors.New("b") })
	err := app.Shutdown()
	if err == nil {
		t.Fatal("expected joined errors")
	}
}

func TestDoubleBoot(t *testing.T) {
	app := lifecycle.NewApp()
	_ = app.Boot()
	if err := app.Boot(); err == nil {
		t.Fatal("second Boot should fail")
	}
}

func TestSetLoggerAndConfig(t *testing.T) {
	app := lifecycle.NewApp()
	log := logger.NewStdoutLogger()
	app.SetLogger(log)
	if app.Logger() != log {
		t.Fatal("SetLogger")
	}
	if app.Container() == nil || app.Config() == nil {
		t.Fatal("container/config should be non-nil")
	}
}
