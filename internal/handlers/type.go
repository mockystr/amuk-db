package handlers

import "github.com/codecrafters-io/redis-starter-go/internal/resp"

type CmdHandler interface {
	Handle(cmd []resp.Value) (resp.Value, error)
}
