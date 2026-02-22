package command

import (
	"context"
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type (
	Stream interface {
		Recv(context.Context) (resp.Value, error)
		Send(context.Context, resp.Value) error
	}
)

type Handler interface {
	IsMutating(cmd []resp.Value) bool
	ResponseToMaster(cmd []resp.Value) bool
}

type UnaryHandler interface {
	Unary(ctx context.Context, inCmd []resp.Value) (resp.Value, error)
}

type StreamHandler interface {
	Stream(ctx context.Context, initialCmds []resp.Value, stream Stream) error
}

var (
	ErrWrongArgumentsCount = errors.New("wrong arguments count")
	ErrWrongKeyType        = errors.New("wrong key type")
	ErrUnknownCommand      = errors.New("unknown command")
)
