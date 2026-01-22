package cmd

import (
	"context"
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/repository"
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type Get struct {
	repo repository.Contract
}

func NewGet(repo repository.Contract) *Get {
	return &Get{
		repo: repo,
	}
}

func (h *Get) Handle(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	if len(cmd) != 2 {
		return resp.NullValue, command.ErrWrongArgumentsCount
	}
	if cmd[1].Type() != resp.BulkStringType {
		return resp.NullValue, errors.New("wrong key type sent")
	}
	return h.repo.Get(cmd[1].String()), nil
}
