package simple_memory

import (
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type Repo struct {
	store map[string]Item
	mu    sync.RWMutex
}

type Item struct {
	val resp.Value
	exp *time.Time
}

func NewRepo() *Repo {
	return &Repo{
		store: make(map[string]Item),
	}
}

func (r *Repo) Get(key string) resp.Value {
	r.mu.RLock()
	defer r.mu.RUnlock()

	item, ok := r.store[key]
	if !ok {
		return resp.NullValue
	}

	if item.exp != nil && time.Now().UnixMicro() > item.exp.UnixMicro() {
		delete(r.store, key)
		return resp.NullValue
	}
	return item.val
}

func (r *Repo) Set(key string, val resp.Value, exp *time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[key] = Item{val: val, exp: exp}
}
