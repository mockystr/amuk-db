package handlers

import "github.com/codecrafters-io/redis-starter-go/internal/resp"

type EchoHandler struct{}

func NewEchoHandler() *EchoHandler {
	return &EchoHandler{}
}

func (h *EchoHandler) Handle(cmd []resp.Value) (resp.Value, error) {
	return cmd[1], nil
}
