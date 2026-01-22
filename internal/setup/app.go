package setup

import (
	"context"
	"flag"
	"log/slog"
	"sync"

	"github.com/codecrafters-io/redis-starter-go/internal/config/memconf"
	"github.com/codecrafters-io/redis-starter-go/internal/repository/memory"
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
)

func NewApp(log *slog.Logger) (*App, func(), error) {
	flag.Parse()

	var (
		extraGoroutines []func(context.Context)
	)

	config := memconf.New()
	memconf.New(
		memconf.WithRDBPath(rdbDir),
		memconf.WithDBFileName(rdbFileName),
	)

	repo, flusher := memory.New(config)
	extraGoroutines = append(extraGoroutines, flusher)

	return &App{
		CmdService: func() (Worker, error) { return serverCmd(log, repo, config) },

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
