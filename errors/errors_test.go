package errors_test

import (
	"bytes"
	stderrors "errors"
	"testing"

	"github.com/vormialabs/vormia-go-core/v2/errors"
	"github.com/vormialabs/vormia-go-core/v2/logger"
)

func TestWrapAndIs(t *testing.T) {
	base := errors.New("root")
	wrapped := errors.Wrap(base, "outer")
	if !errors.Is(wrapped, base) {
		t.Fatal("Is should match base")
	}
	if errors.Wrap(nil, "x") != nil {
		t.Fatal("Wrap nil")
	}
	if errors.Unwrap(wrapped) != base {
		t.Fatal("Unwrap")
	}
}

func TestWrapf(t *testing.T) {
	base := errors.New("root")
	w := errors.Wrapf(base, "failed %d", 3)
	if w == nil || !errors.Is(w, base) {
		t.Fatal("Wrapf")
	}
}

func TestException(t *testing.T) {
	cause := errors.New("db down")
	ex := errors.NewException("query failed", "DB_ERROR").
		WithCause(cause).
		With("table", "users").
		WithContext(map[string]interface{}{"retry": true})

	if ex.Error() == "" {
		t.Fatal("Error empty")
	}
	if !errors.Is(ex, cause) {
		t.Fatal("Is cause")
	}

	var target *errors.Exception
	if !errors.As(ex, &target) {
		t.Fatal("As Exception")
	}
	if target.Context["table"] != "users" || target.Code != "DB_ERROR" {
		t.Fatalf("context/code: %#v", target)
	}
}

func TestJoin(t *testing.T) {
	err := errors.Join(errors.New("a"), errors.New("b"))
	if err == nil {
		t.Fatal("Join")
	}
}

func TestLoggingHandler(t *testing.T) {
	var buf bytes.Buffer
	log := logger.NewWriterLogger(&buf)
	h := errors.NewLoggingHandler(log)

	ex := errors.NewException("boom", "X").With("user", 1)
	h.Handle(ex)
	out := buf.String()
	if out == "" {
		t.Fatal("expected log output")
	}

	h.Handle(nil) // no-op
	errors.NopHandler{}.Handle(stderrors.New("ignored"))
}
