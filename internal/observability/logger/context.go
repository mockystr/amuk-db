package logger

import (
	"context"
	"log/slog"
)

type ContextHandler struct {
	inner slog.Handler
}

func NewContextHandler(inner slog.Handler) *ContextHandler {
	return &ContextHandler{inner: inner}
}

func (h *ContextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if replicaPort, ok := ctx.Value("replica_port").(string); ok && replicaPort != "" {
		r.AddAttrs(slog.String("replica_port", replicaPort))
	}
	if replicaNodeId, ok := ctx.Value("replica_node_id").(string); ok && replicaNodeId != "" {
		r.AddAttrs(slog.String("replica_node_id", replicaNodeId))
	}
	return h.inner.Handle(ctx, r)
}

func (h *ContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &ContextHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h *ContextHandler) WithGroup(name string) slog.Handler {
	return &ContextHandler{inner: h.inner.WithGroup(name)}
}
