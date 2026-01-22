package command

import (
	"context"
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type Handler interface {
	Handle(ctx context.Context, cmd []resp.Value) (resp.Value, error)
}

var (
	ErrWrongArgumentsCount = errors.New("wrong arguments count")
	ErrUnknownCommand      = errors.New("unknown command")
)
