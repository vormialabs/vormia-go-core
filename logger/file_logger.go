package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// closableWriter wraps a writer and becomes a no-op once closed, so log
// writes racing with (or arriving after) Close never hit a closed file.
type closableWriter struct {
	mu     sync.Mutex
	w      io.Writer
	closed bool
}

func (cw *closableWriter) Write(p []byte) (int, error) {
	cw.mu.Lock()
	defer cw.mu.Unlock()
	if cw.closed {
		return len(p), nil
	}
	return cw.w.Write(p)
}

func (cw *closableWriter) close() {
	cw.mu.Lock()
	defer cw.mu.Unlock()
	cw.closed = true
}

// FileLogger writes log lines to a file and mirrors them to stdout.
// Inspired by union3's logs/error.log pattern.
type FileLogger struct {
	mu       sync.Mutex
	file     *os.File
	fileSink *closableWriter
	stdout   io.Writer
	inner    *StdoutLogger
}

// NewFileLogger creates the parent directory if needed, opens path for append,
// and mirrors every line to os.Stdout.
func NewFileLogger(path string) (*FileLogger, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("logger: create log dir %s: %w", dir, err)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("logger: open %s: %w", path, err)
	}

	sink := &closableWriter{w: f}
	// MultiWriter so one write goes to both file and stdout. After Close,
	// the file sink no-ops and lines still reach stdout.
	mw := io.MultiWriter(sink, os.Stdout)
	return &FileLogger{
		file:     f,
		fileSink: sink,
		stdout:   os.Stdout,
		inner:    NewWriterLogger(mw),
	}, nil
}

// SetLevel sets the minimum level on the underlying writer logger.
func (l *FileLogger) SetLevel(level Level) {
	l.inner.SetLevel(level)
}

// Debug logs a debug message.
func (l *FileLogger) Debug(message string, context map[string]interface{}) {
	l.inner.Debug(message, context)
}

// Info logs an info message.
func (l *FileLogger) Info(message string, context map[string]interface{}) {
	l.inner.Info(message, context)
}

// Warn logs a warning message.
func (l *FileLogger) Warn(message string, context map[string]interface{}) {
	l.inner.Warn(message, context)
}

// Error logs an error message.
func (l *FileLogger) Error(message string, err error, context map[string]interface{}) {
	l.inner.Error(message, err, context)
}

// Close stops file writes and closes the underlying log file.
// Logging after Close is safe; lines go to stdout only.
func (l *FileLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	l.fileSink.close()
	err := l.file.Close()
	l.file = nil
	return err
}
