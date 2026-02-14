package setup

import (
	"log/slog"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/net/server"
	"github.com/codecrafters-io/redis-starter-go/internal/replication"
	"github.com/codecrafters-io/redis-starter-go/internal/storage"
)

func serverCmd(log *slog.Logger, store storage.Contract, replManager *replication.Manager, dispatch command.DispatchFunc, config *Config) (Worker, error) {
	connHandler := server.NewConnectionHandler(replManager, dispatch)
	return server.New(log, store, connHandler, server.WithPort(config.Server.Port)), nil
}
