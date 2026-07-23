package logger_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vormialabs/vormia-go-core/v2/logger"
)

func TestStdoutLoggerLevels(t *testing.T) {
	var buf bytes.Buffer
	log := logger.NewWriterLogger(&buf)
	log.SetLevel(logger.LevelWarn)

	log.Debug("d", nil)
	log.Info("i", nil)
	log.Warn("w", map[string]interface{}{"k": "v"})
	log.Error("e", errors.New("boom"), map[string]interface{}{"user": 1})

	out := buf.String()
	if strings.Contains(out, "DEBUG") || strings.Contains(out, " INFO ") {
		t.Fatalf("debug/info should be filtered:\n%s", out)
	}
	if !strings.Contains(out, "[WARN]") || !strings.Contains(out, "k=v") {
		t.Fatalf("warn missing:\n%s", out)
	}
	if !strings.Contains(out, "[ERROR]") || !strings.Contains(out, "error=boom") {
		t.Fatalf("error missing:\n%s", out)
	}
}

func TestParseLevel(t *testing.T) {
	if logger.ParseLevel("debug") != logger.LevelDebug {
		t.Fatal("debug")
	}
	if logger.ParseLevel("WARN") != logger.LevelWarn {
		t.Fatal("warn")
	}
	if logger.ParseLevel("nope") != logger.LevelInfo {
		t.Fatal("default")
	}
}

func TestFileLogger(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	log, err := logger.NewFileLogger(path)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()

	log.SetLevel(logger.LevelDebug)
	log.Info("hello", map[string]interface{}{"n": 1})

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "hello") || !strings.Contains(string(data), "n=1") {
		t.Fatalf("file content: %s", data)
	}
}

func TestLevelString(t *testing.T) {
	if logger.LevelError.String() != "ERROR" {
		t.Fatal(logger.LevelError.String())
	}
}
