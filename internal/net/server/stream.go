package server

import (
	"context"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type stream struct {
	writer *resp.Writer
}

func newStream(writer *resp.Writer) stream {
	return stream{writer: writer}
}

func (s *stream) Send(ctx context.Context, cmd resp.Value) error {
	return s.writer.WriteValue(cmd)
}
