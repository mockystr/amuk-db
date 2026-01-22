package main

import (
	"github.com/codecrafters-io/redis-starter-go/internal/setup"
)

func main() {
	setup.Run(func(app *setup.App) func() (setup.Worker, error) {
		return app.CmdService
	})
}
