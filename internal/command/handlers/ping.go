package handlers

import (
	"context"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Ping struct{}

func NewPing() *Ping {
	return &Ping{}
}

func (h *Ping) IsMutating([]resp.Value) bool       { return false }
func (h *Ping) ResponseToMaster([]resp.Value) bool { return false }

func (h *Ping) Unary(context.Context, []resp.Value) (resp.Value, error) {
	return resp.PongValue, nil
}
