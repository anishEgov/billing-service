package logger

import (
	"context"
	"log/slog"
	"os"
	"time"
)

type Logger struct {
	*slog.Logger
}

type LogLevel string

const (
	LevelDebug LogLevel = "DEBUG"
	LevelInfo  LogLevel = "INFO"
	LevelWarn  LogLevel = "WARN"
	LevelError LogLevel = "ERROR"
)

func New(level LogLevel) *Logger {
	var slogLevel slog.Level
	switch level {
	case LevelDebug:
		slogLevel = slog.LevelDebug
	case LevelInfo:
		slogLevel = slog.LevelInfo
	case LevelWarn:
		slogLevel = slog.LevelWarn
	case LevelError:
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level: slogLevel,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				a.Value = slog.StringValue(time.Now().Format(time.RFC3339))
			}
			return a
		},
	}

	handler := slog.NewJSONHandler(os.Stdout, opts)
	return &Logger{
		Logger: slog.New(handler),
	}
}

func (l *Logger) WithRequestID(ctx context.Context, requestID string) *slog.Logger {
	return l.Logger.With("request_id", requestID)
}

func (l *Logger) WithCorrelationID(ctx context.Context, correlationID string) *slog.Logger {
	return l.Logger.With("correlation_id", correlationID)
}

func (l *Logger) WithTenantID(ctx context.Context, tenantID string) *slog.Logger {
	return l.Logger.With("tenant_id", tenantID)
}

func (l *Logger) WithError(err error) *slog.Logger {
	return l.Logger.With("error", err.Error())
}

func (l *Logger) WithFields(fields map[string]interface{}) *slog.Logger {
	args := make([]interface{}, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}
	return l.Logger.With(args...)
}

type ContextKey string

const (
	LoggerKey       ContextKey = "logger"
	RequestIDKey    ContextKey = "request_id"
	CorrelationIDKey ContextKey = "correlation_id"
	TenantIDKey     ContextKey = "tenant_id"
)

func FromContext(ctx context.Context) *Logger {
	if logger, ok := ctx.Value(LoggerKey).(*Logger); ok {
		return logger
	}
	return New(LevelInfo)
}

func WithContext(ctx context.Context, logger *Logger) context.Context {
	return context.WithValue(ctx, LoggerKey, logger)
}