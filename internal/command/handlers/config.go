package handlers

import (
	"context"
	"errors"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Config struct {
	rdbDir, rdbFileName string
}

func NewConfig(rdbDir, rdbFileName string) *Config {
	return &Config{
		rdbDir:      rdbDir,
		rdbFileName: rdbFileName,
	}
}

func (h *Config) IsMutating(cmd []resp.Value) bool   { return strings.ToUpper(cmd[1].String()) == "GET" }
func (h *Config) ResponseToMaster([]resp.Value) bool { return false }

func (h *Config) Unary(_ context.Context, cmd []resp.Value) (resp.Value, error) {
	if len(cmd) < 3 {
		return resp.NullValue, command.ErrWrongArgumentsCount
	}
	switch strings.ToUpper(cmd[1].String()) {
	case "GET":
		return h.get(cmd)
	default:
		return resp.NullValue, command.ErrUnknownCommand
	}
}

func (h *Config) get(cmd []resp.Value) (resp.Value, error) {
	var response []resp.Value

	for _, configKey := range cmd[2:] {
		var configVal string
		switch configKey.String() {
		case "dir":
			configVal = h.rdbDir
		case "dbfilename":
			configVal = h.rdbFileName
		default:
			return resp.NullValue, errors.New("wrong key type sent")
		}

		response = append(response, configKey, resp.NewBulkString(configVal))
	}

	return resp.NewArray(response...), nil
}
