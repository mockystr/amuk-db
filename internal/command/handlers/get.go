package handlers

import (
	"context"
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/storage"
)

type Get struct {
	store storage.Contract
}

func NewGet(store storage.Contract) *Get {
	return &Get{
		store: store,
	}
}

func (h *Get) IsMutating([]resp.Value) bool       { return false }
func (h *Get) ResponseToMaster([]resp.Value) bool { return false }

func (h *Get) Unary(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	if len(cmd) != 2 {
		return resp.NullValue, command.ErrWrongArgumentsCount
	}
	if cmd[1].Type() != resp.BulkStringType {
		return resp.NullValue, errors.New("wrong key type sent")
	}
	return h.store.Get(cmd[1].String()), nil
}
