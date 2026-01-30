package setup

import (
	"log/slog"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/command/handlers"
	"github.com/codecrafters-io/redis-starter-go/internal/net/server"
	"github.com/codecrafters-io/redis-starter-go/internal/repl"
	"github.com/codecrafters-io/redis-starter-go/internal/storage"
)

func serverCmd(log *slog.Logger, store storage.Contract, replicator *repl.Replicator, config *Config) (Worker, error) {
	commandsRegistry := command.NewRegistry(
		command.WithHandler("ECHO", handlers.NewEcho()),
		command.WithHandler("PING", handlers.NewPing()),
		command.WithHandler("GET", handlers.NewGet(store)),
		command.WithHandler("SET", handlers.NewSet(store)),
		command.WithHandler("CONFIG", handlers.NewConfig(config.RDB.Dir, config.RDB.FileName)),
		command.WithHandler("KEYS", handlers.NewKeys(store)),
		command.WithHandler("INFO", handlers.NewInfo(replicator)),
		command.WithHandler("REPLCONF", handlers.NewReplconf(log, replicator)),
		command.WithHandler("PSYNC", handlers.NewPsync(log, store, replicator)),
	)
	connHandler := server.NewConnectionHandler(commandsRegistry.Dispatch)

	return server.New(log, store, connHandler, server.WithPort(config.Server.Port)), nil
}
