package server

import (
	"log/slog"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/config"
	"github.com/codecrafters-io/redis-starter-go/internal/repository"
)

type options struct {
	log              *slog.Logger
	repo             repository.Contract
	config           config.Contract
	commandsRegistry *command.Registry
}

type Option func(*options)

func WithLogger(log *slog.Logger) Option {
	return func(o *options) {
		o.log = log
	}
}

func WithRepo(repo repository.Contract) Option {
	return func(o *options) {
		o.repo = repo
	}
}

func WithConfig(config config.Contract) Option {
	return func(o *options) {
		o.config = config
	}
}

func WithRegistry(commandsRegistry *command.Registry) Option {
	return func(o *options) {
		o.commandsRegistry = commandsRegistry
	}
}
