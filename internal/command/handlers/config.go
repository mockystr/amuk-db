package handlers

import (
	"context"
	"errors"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/config"
	resp2 "github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Config struct {
	config config.Contract
}

func NewConfig(config config.Contract) *Config {
	return &Config{
		config: config,
	}
}

func (h *Config) Handle(_ context.Context, cmd []resp2.Value) (resp2.Value, error) {
	if len(cmd) < 3 {
		return resp2.NullValue, command.ErrWrongArgumentsCount
	}
	switch strings.ToUpper(cmd[1].String()) {
	case "GET":
		return h.get(cmd)
	default:
		return resp2.NullValue, command.ErrUnknownCommand
	}
}

func (h *Config) get(cmd []resp2.Value) (resp2.Value, error) {
	var response []resp2.Value

	for _, configKey := range cmd[2:] {
		var configVal string
		switch configKey.String() {
		case "dir":
			configVal = h.config.RdbDir()
		case "dbfilename":
			configVal = h.config.RdbFileName()
		default:
			return resp2.NullValue, errors.New("wrong key type sent")
		}

		response = append(response, configKey, resp2.NewBulkString(configVal))
	}

	return resp2.NewArray(response), nil
}
