package handlers

import (
	"context"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Ping struct{}

func NewPing() *Ping {
	return &Ping{}
}

func (h *Ping) Handle(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	return resp.PongValue, nil
}
