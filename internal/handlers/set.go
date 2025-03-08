package handlers

import (
	"errors"
	"strings"
	"time"

	"github.com/codecrafters-io/redis-starter-go/internal/repository"
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
	"github.com/samber/lo"
)

type SetHandler struct {
	repo repository.Contract
}

type handlerSchema struct {
	key string
	val resp.Value
	exp *time.Time
}

func NewSetHandler(repo repository.Contract) *SetHandler {
	return &SetHandler{
		repo: repo,
	}
}

func (h *SetHandler) Handle(cmd []resp.Value) (resp.Value, error) {
	schema, err := h.parseCmd(cmd)
	if err != nil {
		return resp.NullValue, err
	}

	h.repo.Set(schema.key, schema.val, schema.exp)
	return resp.OkValue, nil
}

func (h *SetHandler) parseCmd(cmd []resp.Value) (*handlerSchema, error) {
	if len(cmd) < 3 {
		return nil, ErrNotEnoughArguments
	}
	if cmd[1].Type() != resp.BulkStringType {
		return nil, errors.New("wrong key type sent")
	}

	schema := &handlerSchema{}
	schema.key = cmd[1].String()
	schema.val = cmd[2]

	if len(cmd) > 4 {
		if strings.ToLower(cmd[3].String()) == "px" {
			millis := time.Millisecond * time.Duration(int64(cmd[4].Integer()))
			now := time.Now()
			exp := lo.ToPtr(now.Add(millis))
			schema.exp = exp
		}
	}

	return schema, nil
}
