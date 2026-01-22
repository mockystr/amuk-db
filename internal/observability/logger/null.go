package logger

import (
	"context"
	"log/slog"
)

var Null = newNullLogger()

type discardHandler struct{}

func (discardHandler) Enabled(_ context.Context, _ slog.Level) bool  { return false }
func (discardHandler) Handle(_ context.Context, _ slog.Record) error { return nil }
func (h discardHandler) WithAttrs(_ []slog.Attr) slog.Handler        { return h }
func (h discardHandler) WithGroup(_ string) slog.Handler             { return h }

func newNullLogger() *slog.Logger {
	return slog.New(discardHandler{})
}
