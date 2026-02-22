package command

import (
	"context"
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type (
	StreamOut interface {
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
	Stream(ctx context.Context, inCmds []resp.Value, outCmds StreamOut) error
}

var (
	ErrWrongArgumentsCount = errors.New("wrong arguments count")
	ErrWrongKeyType        = errors.New("wrong key type")
	ErrUnknownCommand      = errors.New("unknown command")
)
