package handlers

import (
	"context"
	"log/slog"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/replication"
)

type Replconf struct {
	log        *slog.Logger
	replicator *replication.Manager
}

func NewReplconf(log *slog.Logger, replicator *replication.Manager) *Replconf {
	return &Replconf{
		log:        log,
		replicator: replicator,
	}
}

func (h *Replconf) IsMutating([]resp.Value) bool {
	return false
}

func (h *Replconf) Unary(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	if len(cmd) != 3 {
		return resp.Value{}, command.ErrWrongArgumentsCount
	}
	h.log.Info("got replconf", "key", cmd[1].String(), "value", cmd[2].String())

	switch strings.ToUpper(cmd[1].String()) {
	case "GET":
		return h.get(cmd)
	default:
		return resp.NullValue, command.ErrUnknownCommand
	}
}

func (h *Replconf) get(cmd []resp.Value) (resp.Value, error) {
	switch strings.ToUpper(cmd[2].String()) {
	case "ACK":
		return resp.NewArray([]resp.Value{
			resp.NewBulkString("replconf"),
			resp.NewBulkString("ack"),
			resp.NewBulkString("0"),
		}), nil
	default:
		return resp.NullValue, command.ErrUnknownCommand
	}
}
