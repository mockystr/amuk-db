package handlers

import "github.com/codecrafters-io/redis-starter-go/internal/resp"

type PingHandler struct{}

func NewPingHandler() *PingHandler {
	return &PingHandler{}
}

func (h *PingHandler) Handle(cmd []resp.Value) (resp.Value, error) {
	return resp.PongValue, nil
}
