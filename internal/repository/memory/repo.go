package memory

import (
	"context"
	"fmt"
	"path"
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/internal/config"
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type Repo struct {
	store  map[string]Item
	mu     sync.RWMutex
	config config.Contract
}

type Item struct {
	val resp.Value
	exp *time.Time
}

func New(config config.Contract) (*Repo, func(ctx context.Context)) {
	repo := &Repo{
		store:  make(map[string]Item),
		config: config,
	}
	return repo, repo.flusher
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

func (r *Repo) flusher(ctx context.Context) {
	t := time.NewTicker(1 * time.Second)

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			filePath := path.Join(r.config.GetRDBPath(), r.config.GetDBFileName())
			fmt.Println(filePath)
		}
	}
}
