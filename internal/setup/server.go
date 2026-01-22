package setup

import (
	"log/slog"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/command/cmd"
	"github.com/codecrafters-io/redis-starter-go/internal/config"
	"github.com/codecrafters-io/redis-starter-go/internal/repository"
	"github.com/codecrafters-io/redis-starter-go/internal/server"
)

func serverCmd(log *slog.Logger, repo repository.Contract, config config.Contract) (Worker, error) {
	commandsRegistry := command.NewRegistry(
		command.WithCommand("ECHO", cmd.NewEcho()),
		command.WithCommand("PING", cmd.NewPing()),
		command.WithCommand("GET", cmd.NewGet(repo)),
		command.WithCommand("SET", cmd.NewSet(repo)),
		command.WithCommand("CONFIG", cmd.NewConfig(config)),
	)

	return server.New(
		server.WithLogger(log),
		server.WithRepo(repo),
		server.WithConfig(config),
		server.WithRegistry(commandsRegistry),
	), nil
}
