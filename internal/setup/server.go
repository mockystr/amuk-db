package setup

import (
	"log/slog"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/command/handlers"
	"github.com/codecrafters-io/redis-starter-go/internal/config"
	"github.com/codecrafters-io/redis-starter-go/internal/server"
	"github.com/codecrafters-io/redis-starter-go/internal/storage"
)

func serverCmd(log *slog.Logger, store storage.Contract, config config.Contract) (Worker, error) {
	commandsRegistry := command.NewRegistry(
		command.WithHandler("ECHO", handlers.NewEcho()),
		command.WithHandler("PING", handlers.NewPing()),
		command.WithHandler("GET", handlers.NewGet(store)),
		command.WithHandler("SET", handlers.NewSet(store)),
		command.WithHandler("CONFIG", handlers.NewConfig(config)),
		command.WithHandler("KEYS", handlers.NewKeys(store)),
	)
	connHandler := server.NewConnectionHandler(commandsRegistry.Dispatch)

	return server.New(log, store, config, connHandler), nil
}
