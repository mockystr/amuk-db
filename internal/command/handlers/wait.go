package handlers

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/replication"
)

type Wait struct {
	log *slog.Logger
	rm  *replication.Manager
}

func (h *Wait) IsMutating(cmd []resp.Value) bool   { return false }
func (h *Wait) ResponseToMaster([]resp.Value) bool { return true }

func NewWait(log *slog.Logger, rm *replication.Manager) *Wait {
	return &Wait{
		log: log,
		rm:  rm,
	}
}

func (h *Wait) Unary(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	if len(cmd) != 3 {
		return resp.Value{}, command.ErrWrongArgumentsCount
	}

	replicasMinCount, waitMs := cmd[1], cmd[2]
	ctx, cancel := context.WithTimeout(ctx, time.Duration(waitMs.Integer())*time.Millisecond)
	defer cancel()
	waitedCount, err := h.rm.Wait(ctx, replicasMinCount.Integer())
	if err != nil && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		return resp.Value{}, err
	}
	return resp.NewInteger(waitedCount), nil
}
