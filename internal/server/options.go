package server

import (
	"github.com/codecrafters-io/redis-starter-go/internal/repository"
)

type options struct {
	repo repository.Contract
}

type Option func(*options)

func newOptions(opts ...Option) options {
	o := options{}
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

func WithRepo(repo repository.Contract) Option {
	return func(o *options) {
		o.repo = repo
	}
}
