package handlers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/repl"
	"github.com/codecrafters-io/redis-starter-go/internal/storage"
)

type Psync struct {
	log        *slog.Logger
	store      storage.Contract
	replicator *repl.Replicator
}

func NewPsync(log *slog.Logger, store storage.Contract, replicator *repl.Replicator) *Psync {
	return &Psync{
		log:        log,
		store:      store,
		replicator: replicator,
	}
}

func (h *Psync) Handle(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	if !h.replicator.IsMaster() {
		return resp.Value{}, fmt.Errorf("node is not a master")
	}
	info := h.replicator.Info()

	rdbBuff := bytes.Buffer{}
	if err := h.store.Flush(&rdbBuff); err != nil {
		return resp.Value{}, err
	}
	rdbContent, err := io.ReadAll(&rdbBuff)
	if err != nil {
		return resp.Value{}, err
	}

	response := []resp.Value{
		resp.NewSimpleString(fmt.Sprintf("FULLRESYNC %s %d", info.ID, info.Offset)),
		resp.NewRDB(rdbContent),
	}

	return resp.NewSequence(response), nil
}
