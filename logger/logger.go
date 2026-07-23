package logger

// Logger is the abstract logging interface used across the Vormia ecosystem.
type Logger interface {
	Debug(message string, context map[string]interface{})
	Info(message string, context map[string]interface{})
	Warn(message string, context map[string]interface{})
	Error(message string, err error, context map[string]interface{})
	SetLevel(level Level)
}
