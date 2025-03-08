package main

import (
	"github.com/codecrafters-io/redis-starter-go/internal/repository/simple_memory"
	"github.com/codecrafters-io/redis-starter-go/internal/server"
)

func main() {
	repo := simple_memory.NewRepo()
	srv := server.NewServer(server.WithRepo(repo))
	srv.Run()
}
