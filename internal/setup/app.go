package setup

import (
	"context"
	"log/slog"
	"sync"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/command/handlers"
	"github.com/codecrafters-io/redis-starter-go/internal/replication"
)

type Worker interface {
	Run(ctx context.Context) error
}

type App struct {
	CmdService func() (Worker, error)

	ExtraGoroutines []func(context.Context)
}

func NewApp(log *slog.Logger, config *Config) (*App, func(), error) {
	var extraGoroutines []func(context.Context)

	store := createStore(log, config)
	if err := store.Initialize(); err != nil {
		return nil, nil, err
	}

	replManager := replication.NewManager(
		log,
		config.Replication.Role,
		config.Replication.InitialID,
		replication.WithPort(config.Server.Port),
		replication.WithMasterHost(config.Replication.MasterHost),
		replication.WithMasterPort(config.Replication.MasterPort),
	)

	commandsRegistry := command.NewRegistry(
		command.WithHandler("ECHO", handlers.NewEcho()),
		command.WithHandler("PING", handlers.NewPing()),
		command.WithHandler("GET", handlers.NewGet(store)),
		command.WithHandler("SET", handlers.NewSet(store)),
		command.WithHandler("CONFIG", handlers.NewConfig(config.RDB.Dir, config.RDB.FileName)),
		command.WithHandler("KEYS", handlers.NewKeys(store)),
		command.WithHandler("INFO", handlers.NewInfo(replManager)),
		command.WithHandler("REPLCONF", handlers.NewReplconf(log, replManager)),
		command.WithHandler("PSYNC", handlers.NewPsync(log, store, replManager)),
		command.WithHandler("WAIT", handlers.NewWait(log, replManager)),
	)
	replManager.SetDispatch(commandsRegistry.Dispatch)

	extraGoroutines = append(extraGoroutines, replManager.Synchronize)

	return &App{
		CmdService: func() (Worker, error) { return serverCmd(log, store, replManager, commandsRegistry.Dispatch, config) },

		ExtraGoroutines: extraGoroutines,
	}, func() {}, nil
}

func (a *App) RunExtraGoroutinesAsync(ctx context.Context) (wait func()) {
	wg := sync.WaitGroup{}
	for _, goro := range a.ExtraGoroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()

			goro(ctx)
		}()
	}

	return wg.Wait
}
