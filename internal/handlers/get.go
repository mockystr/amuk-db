package handlers

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/repository"
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type GetHandler struct {
	repo repository.Contract
}

func NewGetHandler(repo repository.Contract) *GetHandler {
	return &GetHandler{
		repo: repo,
	}
}

func (h *GetHandler) Handle(cmd []resp.Value) (resp.Value, error) {
	if len(cmd) != 2 {
		return resp.NullValue, ErrNotEnoughArguments
	}
	if cmd[1].Type() != resp.BulkStringType {
		return resp.NullValue, errors.New("wrong key type sent")
	}
	return h.repo.Get(cmd[1].String()), nil
}
