package repository

import "github.com/codecrafters-io/redis-starter-go/internal/resp"

type Contract interface {
	Get(key string) resp.Value
	Set(key string, val resp.Value)
}
