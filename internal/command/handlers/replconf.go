package handlers

import (
	"context"
	"log/slog"
	"strconv"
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

func (h *Replconf) IsMutating([]resp.Value) bool { return false }

func (h *Replconf) ResponseToMaster(cmd []resp.Value) bool {
	return len(cmd) > 1 && strings.ToUpper(cmd[1].String()) == "GETACK"
}

func (h *Replconf) Unary(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	if len(cmd) != 3 {
		return resp.Value{}, command.ErrWrongArgumentsCount
	}
	h.log.Info("got replconf", "key", cmd[1].String(), "value", cmd[2].String())

	switch strings.ToUpper(cmd[1].String()) {
	case "GETACK":
		return resp.NewArray([]resp.Value{
			resp.NewBulkString("REPLCONF"),
			resp.NewBulkString("ACK"),
			resp.NewBulkString(strconv.Itoa(h.replicator.Offset())),
		}), nil
	default:
		// mute unknown cmd errors here
		return resp.OkValue, nil
	}
}
