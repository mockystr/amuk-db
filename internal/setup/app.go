package setup

import (
	"context"
	"log/slog"
	"sync"

	"github.com/codecrafters-io/redis-starter-go/internal/repl"
)

type Worker interface {
	Run(ctx context.Context) error
}

type App struct {
	CmdService func() (Worker, error)

	ExtraGoroutines []func(context.Context)
}

func NewApp(log *slog.Logger) (*App, func(), error) {
	var extraGoroutines []func(context.Context)
	config := NewConfig()

	store := createStore(log, config)
	if err := store.Initialize(); err != nil {
		return nil, nil, err
	}

	replicator := repl.NewReplicator(
		log,
		config.Replication.Role,
		config.Replication.InitialID,
		repl.WithPort(config.Server.Port),
		repl.WithMasterHost(config.Replication.MasterHost),
		repl.WithMasterPort(config.Replication.MasterPort),
	)
	extraGoroutines = append(extraGoroutines, replicator.Synchronize)

	return &App{
		CmdService: func() (Worker, error) { return serverCmd(log, store, replicator, config) },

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
