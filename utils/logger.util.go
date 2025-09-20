package utils

import (
	"context"
	"log/slog"
	"os"
	"time"
)

func Logger() *slog.Logger {
	logger := slog.New(slog.NewJSONHandler(newLogWriter(os.Stdout), nil))
	return logger
}

// logWriter is a wrapper to add space before log output
type logWriter struct {
	wrapped *os.File
}

func newLogWriter(w *os.File) *logWriter {
	return &logWriter{wrapped: w}
}

func (lw *logWriter) Write(p []byte) (n int, err error) {
	newP := append([]byte("\n"), p...) // prepend a space
	return lw.wrapped.Write(newP)
}

type HTTPLogOptions struct {
	Ctx         context.Context
	TraceID     string
	Message     string
	Method      string
	Url         string
	StartTime   time.Time
	UserAgent   string
	RemoteIP    string
	Status      int
	ContentType string
	Headers     map[string][]string
	BodyMap     map[string]any
	Response    any
	Err         error
}

func LogHTTP(opts HTTPLogOptions) {
	duration := time.Since(opts.StartTime).Milliseconds()
	fields := []slog.Attr{
		slog.String("trace_id", opts.TraceID),
		slog.String("http_url", opts.Url),
		slog.String("http_method", opts.Method),
		slog.String("content_type", opts.ContentType),
		slog.String("user_agent", opts.UserAgent),
		slog.String("remote_ip", opts.RemoteIP),
		slog.Int("http_status", opts.Status),
		slog.Any("http_request", opts.BodyMap),
		slog.Int64("http_duration_ms", duration),
	}

	if opts.Headers != nil {
		fields = append(fields, slog.Any("http_headers", opts.Headers))
	}

	if opts.Err != nil {
		fields = append(fields, slog.String("error", opts.Err.Error()))
	}

	if opts.Response != nil {
		fields = append(fields, slog.Any("http_response", opts.Response))
	}

	Logger().LogAttrs(opts.Ctx, slog.LevelInfo, opts.Message, fields...)
}

func ErrorLog(ctx context.Context, msg string, err error, traceID ...string) {
	fields := []slog.Attr{
		slog.String("errors", err.Error()),
	}
	if traceID != nil {
		fields = append(fields, slog.String("trace_id", traceID[0]))
	}
	Logger().LogAttrs(ctx, slog.LevelError, msg, fields...)
}
