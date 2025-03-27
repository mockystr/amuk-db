package handlers

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/server/config"
)

type ConfigGetHandler struct {
	config config.Contract
}

func NewConfigGetHandler(config config.Contract) *ConfigGetHandler {
	return &ConfigGetHandler{
		config: config,
	}
}

func (h *ConfigGetHandler) Handle(cmd []resp.Value) (resp.Value, error) {
	if len(cmd) < 3 {
		return resp.NullValue, ErrNotEnoughArguments
	}

	var response []resp.Value

	for _, configKey := range cmd[2:] {
		var configVal string
		switch configKey.String() {
		case "dir":
			configVal = h.config.GetRDBPath()
		case "dbfilename":
			configVal = h.config.GetDBFileName()
		default:
			return resp.NullValue, errors.New("wrong key type sent")
		}

		response = append(response, configKey, resp.NewBulkString(configVal))
	}

	return resp.NewArray(response), nil
}
