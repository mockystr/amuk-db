package simple_memory

import (
	"sync"

	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type Repo struct {
	store map[string]resp.Value
	mu    sync.RWMutex
}

func NewRepo() *Repo {
	return &Repo{
		store: make(map[string]resp.Value),
	}
}

func (r *Repo) Get(key string) resp.Value {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if val, ok := r.store[key]; ok {
		return val
	}
	return resp.NullValue
}

func (r *Repo) Set(key string, val resp.Value) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[key] = val
}
