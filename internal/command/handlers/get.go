package handlers

import (
	"context"
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	resp2 "github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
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

func (h *Get) Handle(ctx context.Context, cmd []resp2.Value) (resp2.Value, error) {
	if len(cmd) != 2 {
		return resp2.NullValue, command.ErrWrongArgumentsCount
	}
	if cmd[1].Type() != resp2.BulkStringType {
		return resp2.NullValue, errors.New("wrong key type sent")
	}
	return h.store.Get(cmd[1].String()), nil
}
