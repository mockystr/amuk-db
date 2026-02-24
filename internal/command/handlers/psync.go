package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/replication"
	"github.com/codecrafters-io/redis-starter-go/internal/storage"
	"github.com/google/uuid"
)

type Psync struct {
	log        *slog.Logger
	store      storage.Contract
	replicator *replication.Manager
	mu         sync.Mutex  // protects stream Send/Recv during concurrent callback calls
}

func NewPsync(log *slog.Logger, store storage.Contract, replicator *replication.Manager) *Psync {
	return &Psync{
		log:        log,
		store:      store,
		replicator: replicator,
	}
}

func (h *Psync) IsMutating([]resp.Value) bool       { return false }
func (h *Psync) ResponseToMaster([]resp.Value) bool { return false }

func (h *Psync) Stream(ctx context.Context, initialCmds []resp.Value, stream command.Stream) error {
	if !h.replicator.IsMaster() {
		return fmt.Errorf("node is not a master")
	}
	if err := h.sendRdb(ctx, stream); err != nil {
		return err
	}

	replicaId := uuid.New()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	callback := func(ctx context.Context, val resp.Value, waitResp bool) (resp.Value, error) {
		err := stream.Send(ctx, val)
		if err != nil {
			h.log.ErrorContext(ctx, "failed to send command", "error", err)

			// context cancellation while waiting response doesn't stop replication logic
			if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				h.log.ErrorContext(ctx, "errors reason is not context abortion. cancelling replication", "error", err)
				cancel()
			}
			return resp.Value{}, err
		}
		if !waitResp {
			return resp.Value{}, nil
		}

		recvCmd, err := stream.Recv(ctx)
		if err != nil {
			h.log.ErrorContext(ctx, "failed to receive command", "error", err)
			// context cancellation while waiting response doesn't stop replication logic
			if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				h.log.ErrorContext(ctx, "errors reason is not context abortion. cancelling replication", "error", err)
				cancel()
			}
			return resp.Value{}, err
		}
		h.log.InfoContext(ctx, "handled callback", "cmd", val.String(), "replica_node_id_from_handler", replicaId)
		return recvCmd, nil
	}
	h.replicator.SubscribeOnMutatingCmds(replicaId, callback)
	defer h.replicator.UnsubscribeOnMutatingCmds(replicaId, "closing")

	<-ctx.Done()

	return nil
}

func (h *Psync) sendRdb(ctx context.Context, stream command.Stream) error {
	var err error

	info := h.replicator.Info()
	rdbBuff := bytes.Buffer{}
	if err = h.store.Flush(&rdbBuff); err != nil {
		return err
	}

	rdbContent, err := io.ReadAll(&rdbBuff)
	if err != nil {
		return err
	}

	fullResync := resp.NewSimpleString(fmt.Sprintf("FULLRESYNC %s %d", info.ID, info.Offset))
	if err = stream.Send(ctx, fullResync); err != nil {
		return err
	}

	if err = stream.Send(ctx, resp.NewBulkString(string(rdbContent), resp.WithNoTrailing())); err != nil {
		return err
	}

	return nil
}
