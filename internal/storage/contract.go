package storage

import (
	"io"
	"time"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Contract interface {
	Get(key string) resp.Value
	Set(key string, val resp.Value, exp *time.Time)
	Keys(pattern string) resp.Value
	Flush(writer io.Writer) error
}
