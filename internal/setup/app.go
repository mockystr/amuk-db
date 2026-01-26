package setup

import (
	"context"
	"flag"
	"log/slog"
	"sync"

	"github.com/codecrafters-io/redis-starter-go/internal/config/memconf"
	"github.com/codecrafters-io/redis-starter-go/internal/storage"
)

type Worker interface {
	Run(ctx context.Context) error
}

type App struct {
	CmdService func() (Worker, error)

	ExtraGoroutines []func(context.Context)
}

var (
	rdbDir      = flag.String("dir", "", "RDB directory")
	rdbFileName = flag.String("dbfilename", "", "RDB file name")
	port        = flag.Int("port", 0, "DB Port")
)

func NewApp(log *slog.Logger) (*App, func(), error) {
	flag.Parse()

	var (
		extraGoroutines []func(context.Context)
	)

	config := memconf.New(
		memconf.WithRDBPath(*rdbDir),
		memconf.WithDBFileName(*rdbFileName),
		memconf.WithPort(*port),
	)

	store, fsSyncer := storage.New(log, config)
	extraGoroutines = append(extraGoroutines, fsSyncer)

	if err := store.Initialize(); err != nil {
		return nil, nil, err
	}

	return &App{
		CmdService: func() (Worker, error) { return serverCmd(log, store, config) },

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
