package handlers

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/repository"
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type SetHandler struct {
	repo repository.Contract
}

func NewSetHandler(repo repository.Contract) *SetHandler {
	return &SetHandler{
		repo: repo,
	}
}

func (h *SetHandler) Handle(cmd []resp.Value) (resp.Value, error) {
	if len(cmd) != 3 {
		return resp.NullValue, ErrNotEnoughArguments
	}
	if cmd[1].Type() != resp.BulkStringType {
		return resp.NullValue, errors.New("wrong key type sent")
	}
	h.repo.Set(cmd[1].String(), cmd[2])
	return resp.OkValue, nil
}
