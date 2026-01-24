package storage

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/internal/config"
	resp2 "github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Store struct {
	store  map[string]Item
	mu     sync.RWMutex
	config config.Contract
}

type Item struct {
	key string
	val resp2.Value
	exp *time.Time
}

func New(config config.Contract) (*Store, func(ctx context.Context)) {
	store := &Store{
		store:  make(map[string]Item),
		config: config,
	}
	return store, store.fsSyncer
}

func (r *Store) Initialize() error {
	return nil
}

func (r *Store) fsSyncer(ctx context.Context) {
	t := time.NewTicker(1 * time.Second)

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			filePath := r.config.RdbPath()
			fmt.Println(filePath)
		}
	}
}

func (r *Store) Get(key string) resp2.Value {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.getItemLocked(key, true)
}

func (r *Store) Set(key string, val resp2.Value, exp *time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[key] = Item{key: key, val: val, exp: exp}
}

func (r *Store) Keys(pattern string) resp2.Value {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var items []resp2.Value
	for key := range r.store {
		if val := r.getItemLocked(key, true); !val.IsNull() {
			items = append(items, val)
		}
	}
	return resp2.NewArray(items)
}

func (r *Store) getItemLocked(key string, deleteIfExpired bool) resp2.Value {
	item, ok := r.store[key]
	if !ok {
		return resp2.NullValue
	}

	if item.exp != nil && time.Now().UnixMicro() > item.exp.UnixMicro() {
		if deleteIfExpired {
			delete(r.store, item.key)
		}
		return resp2.NullValue
	}
	return item.val
}
