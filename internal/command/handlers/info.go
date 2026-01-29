package handlers

import (
	"context"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/repl"
)

type Info struct {
	replicator *repl.Replicator
}

func NewInfo(replicator *repl.Replicator) *Info {
	return &Info{
		replicator: replicator,
	}
}

func (h *Info) Handle(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	return resp.NewBulkString(h.replicator.Info().String()), nil
}
