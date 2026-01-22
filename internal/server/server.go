package server

import (
	"context"
	"fmt"
	"net"

	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type Server struct {
	options
}

func New(opts ...Option) *Server {
	o := options{}
	for _, opt := range opts {
		opt(&o)
	}

	return &Server{
		options: o,
	}
}

func (s *Server) Run(ctx context.Context) error {
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		return fmt.Errorf("failed to bind to port 6379")
	}

	go func() {
		<-ctx.Done()
		_ = l.Close()
	}()

	for {
		conn, err := l.Accept()
		if err != nil {
			return fmt.Errorf("error acceping connection: %w", err)
		}

		go func() {
			connHandler := NewConnectionHandler(resp.NewReader(conn), resp.NewWriter(conn), s.commandsRegistry.Dispatch)
			err := connHandler.Handle(ctx)
			if err != nil {
				s.log.Error("error while handling connection", "err", err.Error())
			}
		}()
	}
}
