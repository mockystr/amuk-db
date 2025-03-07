package main

import (
	"github.com/codecrafters-io/redis-starter-go/internal/server"
)

func main() {
	srv := server.NewServer()
	srv.Run()
}
