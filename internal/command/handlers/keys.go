package handlers

import (
	"context"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/storage"
)

type Keys struct {
	store storage.Contract
}

func NewKeys(store storage.Contract) *Keys {
	return &Keys{
		store: store,
	}
}

func (h *Keys) IsMutating([]resp.Value) bool       { return false }
func (h *Keys) ResponseToMaster([]resp.Value) bool { return false }

func (h *Keys) Unary(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	if err := h.Validate(cmd); err != nil {
		return resp.Value{}, err
	}

	return h.store.Keys(cmd[1].String()), nil
}

func (h *Keys) Validate(cmd []resp.Value) error {
	if len(cmd) != 2 {
		return command.ErrWrongArgumentsCount
	}
	if cmd[1].Type() != resp.BulkStringType {
		return command.ErrWrongKeyType
	}
	return nil
}
