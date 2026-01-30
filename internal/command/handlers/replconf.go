package handlers

import (
	"context"
	"log/slog"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/repl"
)

type Replconf struct {
	log        *slog.Logger
	replicator *repl.Replicator
}

func NewReplconf(log *slog.Logger, replicator *repl.Replicator) *Replconf {
	return &Replconf{
		log:        log,
		replicator: replicator,
	}
}

func (h *Replconf) Handle(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	if len(cmd) != 3 {
		return resp.Value{}, command.ErrWrongArgumentsCount
	}
	h.log.Info("got replconf", "key", cmd[1].String(), "value", cmd[2].String())
	return resp.OkValue, nil
}
