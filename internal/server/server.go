package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/codecrafters-io/redis-starter-go/internal/config"
	resp2 "github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/storage"
)

type Server struct {
	options
	log         *slog.Logger
	store       storage.Contract
	config      config.Contract
	connHandler *ConnectionHandler
}

func New(
	log *slog.Logger,
	store storage.Contract,
	config config.Contract,
	connHandler *ConnectionHandler,
	opts ...Option,
) *Server {
	o := options{}
	for _, opt := range opts {
		opt(&o)
	}

	return &Server{
		options: o,

		log:         log,
		store:       store,
		config:      config,
		connHandler: connHandler,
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
			err := s.connHandler.Handle(ctx, resp2.NewReader(conn), resp2.NewWriter(conn))
			if err != nil {
				s.log.Error("error while handling connection", "err", err.Error())
			}
		}()
	}
}
