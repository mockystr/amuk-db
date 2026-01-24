package handlers

import (
	"context"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	resp2 "github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Echo struct{}

func NewEcho() *Echo {
	return &Echo{}
}

func (h *Echo) Handle(ctx context.Context, cmd []resp2.Value) (resp2.Value, error) {
	if len(cmd) != 2 {
		return resp2.NullValue, command.ErrWrongArgumentsCount
	}
	return cmd[1], nil
}
