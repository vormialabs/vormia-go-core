package errors

import "github.com/vormialabs/vormia-go-core/v2/logger"

// Handler processes errors (e.g. log them, report to a tracker).
type Handler interface {
	Handle(err error)
}

// LoggingHandler logs errors via a Logger.
type LoggingHandler struct {
	logger logger.Logger
}

// NewLoggingHandler creates a Handler that logs via l.
func NewLoggingHandler(l logger.Logger) *LoggingHandler {
	return &LoggingHandler{logger: l}
}

// Handle logs the error. Exception context is included when available.
func (h *LoggingHandler) Handle(err error) {
	if err == nil || h.logger == nil {
		return
	}

	ctx := map[string]interface{}{}
	var ex *Exception
	if As(err, &ex) {
		for k, v := range ex.Context {
			ctx[k] = v
		}
		if ex.Code != "" {
			ctx["code"] = ex.Code
		}
	}

	h.logger.Error(err.Error(), err, ctx)
}

// NopHandler discards all errors.
type NopHandler struct{}

// Handle does nothing.
func (NopHandler) Handle(err error) {}
