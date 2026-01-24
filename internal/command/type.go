package command

import (
	"context"
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Handler interface {
	Handle(ctx context.Context, cmd []resp.Value) (resp.Value, error)
}

var (
	ErrWrongArgumentsCount = errors.New("wrong arguments count")
	ErrWrongKeyType        = errors.New("wrong key type")
	ErrUnknownCommand      = errors.New("unknown command")
)
