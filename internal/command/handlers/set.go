package handlers

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/storage"
	"github.com/samber/lo"
)

type Set struct {
	store storage.Contract
}

type handlerSchema struct {
	key string
	val resp.Value
	exp *time.Time
}

func NewSet(store storage.Contract) *Set {
	return &Set{
		store: store,
	}
}

func (h *Set) IsMutating([]resp.Value) bool       { return true }
func (h *Set) ResponseToMaster([]resp.Value) bool { return false }

func (h *Set) Unary(ctx context.Context, cmd []resp.Value) (resp.Value, error) {
	schema, err := h.parseCmd(cmd)
	if err != nil {
		return resp.NullValue, err
	}

	h.store.Set(schema.key, schema.val, schema.exp)
	return resp.OkValue, nil
}

func (h *Set) parseCmd(cmd []resp.Value) (*handlerSchema, error) {
	if len(cmd) < 3 {
		return nil, command.ErrWrongArgumentsCount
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
