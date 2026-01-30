package handlers

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/repl"
)

type Psync struct {
	log        *slog.Logger
	replicator *repl.Replicator
}

func NewPsync(log *slog.Logger, replicator *repl.Replicator) *Psync {
	return &Psync{
		log:        log,
		replicator: replicator,
	}
}

func (h *Psync) Handle(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	if !h.replicator.IsMaster() {
		return resp.Value{}, fmt.Errorf("node is not a master")
	}
	info := h.replicator.Info()

	return resp.NewSimpleString(fmt.Sprintf("FULLRESYNC %s %d", info.ID, info.Offset)), nil
}
