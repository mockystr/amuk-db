package handlers

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type CmdHandler interface {
	Handle(cmd []resp.Value) (resp.Value, error)
}

var ErrNotEnoughArguments = errors.New("not enough arguments")
var ErrInvalidSchema = errors.New("invalid schema")
