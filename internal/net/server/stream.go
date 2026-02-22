package server

import (
	"context"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type stream struct {
	reader *resp.Reader
	writer *resp.Writer
}

func newStream(reader *resp.Reader, writer *resp.Writer) stream {
	return stream{reader: reader, writer: writer}
}

func (s *stream) Send(ctx context.Context, cmd resp.Value) error {
	return s.writer.WriteValue(cmd)
}

func (s *stream) Recv(ctx context.Context) (resp.Value, error) {
	resCh := make(chan resp.Value, 1)
	errCh := make(chan error, 1)
	defer close(resCh)
	defer close(errCh)

	go func() {
		v, err := s.reader.ReadValue(true)
		if err != nil {
			errCh <- err
		} else {
			resCh <- v
		}
	}()

	select {
	case <-ctx.Done():
		return resp.Value{}, ctx.Err()
	case v := <-resCh:
		return v, nil
	case err := <-errCh:
		return resp.Value{}, err
	}
}
