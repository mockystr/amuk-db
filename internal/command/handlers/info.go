package handlers

import (
	"context"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/replication"
)

type Info struct {
	replicator *replication.Manager
}

func NewInfo(replicator *replication.Manager) *Info {
	return &Info{
		replicator: replicator,
	}
}

func (h *Info) IsMutating([]resp.Value) bool       { return false }
func (h *Info) ResponseToMaster([]resp.Value) bool { return false }

func (h *Info) Unary(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	return resp.NewBulkString(h.replicator.Info().String()), nil
}
