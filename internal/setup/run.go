package setup

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

const (
	success = 0
	fail    = 1
)

type cmdCallback func(app *App) func() (Worker, error)

func Run(callback cmdCallback) {
	exitCode := success
	if err := run(callback); err != nil {
		fmt.Printf("application finished with an error err=%v", err)
		exitCode = fail
	}
	os.Exit(exitCode)
}

func run(callback cmdCallback) (resultErr error) {
	if callback == nil {
		return errors.New("callback required")
	}

	defer func() {
		if panicErr := recover(); panicErr != nil {
			resultErr = fmt.Errorf("%v", panicErr)
		}
	}()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	config := NewConfig()

	log := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
	).With("role", config.Replication.Role)

	app, clean, err := NewApp(log, config)
	if err != nil {
		return err
	}
	defer clean()

	goroCtx, cancelGoros := context.WithCancel(ctx)
	defer cancelGoros()
	waitGoros := app.RunExtraGoroutinesAsync(goroCtx)

	cmd, err := callback(app)()
	if err != nil {
		return err
	}

	log.Info("running cmd")
	err = cmd.Run(ctx)
	log.Info("waiting for goroutines to finish")

	cancelGoros()
	waitGoros()

	log.Info("finished")

	return err
}
