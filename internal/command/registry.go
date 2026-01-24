package command

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type (
	registryOptions struct {
		commands map[string]Handler
	}

	RegistryOption func(*registryOptions)
)

func WithHandler(name string, h Handler) RegistryOption {
	return func(options *registryOptions) {
		options.commands[strings.ToUpper(name)] = h
	}
}

type DispatchFunc func(request []resp.Value) (Handler, error)

type Registry struct {
	registryOptions
}

func NewRegistry(opts ...RegistryOption) *Registry {
	o := registryOptions{
		commands: make(map[string]Handler),
	}
	for _, opt := range opts {
		opt(&o)
	}
	return &Registry{
		registryOptions: o,
	}
}

func (r *Registry) Dispatch(request []resp.Value) (Handler, error) {
	if len(request) == 0 {
		return nil, fmt.Errorf("empty command")
	}

	if handler, ok := r.commands[strings.ToUpper(request[0].String())]; ok {
		return handler, nil
	}
	return nil, ErrUnknownCommand
}
