package main

import (
	"fmt"

	"github.com/codecrafters-io/redis-starter-go/internal/cmd"
)

func main() {
	// тут чего-то явно не хватает, выглядит убого
	root := cmd.NewRootCmd()
	err := root.Execute()
	fmt.Printf("%+v\n", err)
}
