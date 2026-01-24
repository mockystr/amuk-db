package handlers

import (
	"context"

	resp2 "github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Ping struct{}

func NewPing() *Ping {
	return &Ping{}
}

func (h *Ping) Handle(ctx context.Context, cmd []resp2.Value) (resp2.Value, error) {
	return resp2.PongValue, nil
}
