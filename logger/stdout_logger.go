package logger

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// StdoutLogger writes structured log lines to an io.Writer (default: os.Stdout).
type StdoutLogger struct {
	mu     sync.Mutex
	out    io.Writer
	level  Level
	prefix string
}

// NewStdoutLogger creates a logger that writes to stdout at LevelInfo.
func NewStdoutLogger() *StdoutLogger {
	return &StdoutLogger{
		out:   os.Stdout,
		level: LevelInfo,
	}
}

// NewWriterLogger creates a logger that writes to the given writer.
func NewWriterLogger(w io.Writer) *StdoutLogger {
	return &StdoutLogger{
		out:   w,
		level: LevelInfo,
	}
}

// SetLevel sets the minimum level that will be emitted.
func (l *StdoutLogger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// Debug logs a debug message.
func (l *StdoutLogger) Debug(message string, context map[string]interface{}) {
	l.log(LevelDebug, message, nil, context)
}

// Info logs an info message.
func (l *StdoutLogger) Info(message string, context map[string]interface{}) {
	l.log(LevelInfo, message, nil, context)
}

// Warn logs a warning message.
func (l *StdoutLogger) Warn(message string, context map[string]interface{}) {
	l.log(LevelWarn, message, nil, context)
}

// Error logs an error message with an optional error value.
func (l *StdoutLogger) Error(message string, err error, context map[string]interface{}) {
	l.log(LevelError, message, err, context)
}

func (l *StdoutLogger) log(level Level, message string, err error, context map[string]interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if level < l.level {
		return
	}

	ts := time.Now().Format("2006-01-02 15:04:05")
	var b strings.Builder
	b.WriteString(fmt.Sprintf("[%s] %s %s", level.String(), ts, message))

	if err != nil {
		b.WriteString(fmt.Sprintf(" error=%v", err))
	}

	if len(context) > 0 {
		keys := make([]string, 0, len(context))
		for k := range context {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			b.WriteString(fmt.Sprintf(" %s=%v", k, context[k]))
		}
	}

	fmt.Fprintln(l.out, b.String())
}
