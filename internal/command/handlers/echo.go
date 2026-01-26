package handlers

import (
	"context"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Echo struct{}

func NewEcho() *Echo {
	return &Echo{}
}

func (h *Echo) Handle(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	if len(cmd) != 2 {
		return resp.NullValue, command.ErrWrongArgumentsCount
	}
	return cmd[1], nil
}
