package handlers

import (
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type EchoHandler struct{}

func NewEchoHandler() *EchoHandler {
	return &EchoHandler{}
}

func (h *EchoHandler) Handle(cmd []resp.Value) (resp.Value, error) {
	if len(cmd) != 2 {
		return resp.NullValue, ErrNotEnoughArguments
	}
	return cmd[1], nil
}
