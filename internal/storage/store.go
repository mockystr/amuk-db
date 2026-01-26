package storage

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/internal/config"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/rdb"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Store struct {
	log    *slog.Logger
	store  map[string]Item
	mu     sync.RWMutex
	config config.Contract
}

type Item struct {
	key string
	val resp.Value
	exp *time.Time
}

func New(log *slog.Logger, config config.Contract) (*Store, func(ctx context.Context)) {
	store := &Store{
		log:    log,
		store:  make(map[string]Item),
		config: config,
	}
	return store, store.fsSyncer
}

func (r *Store) Initialize() error {
	f, err := os.Open(r.config.RdbPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			r.log.Warn("rdb file does not exist", "path", r.config.RdbPath())
			return nil
		}
		return err
	}
	defer func() {
		if err := f.Close(); err != nil {
			r.log.Warn("failed to close rdb file", "path", r.config.RdbPath())
		}
	}()

	rdbParser := rdb.NewParser(r.log, f)
	objects, err := rdbParser.Parse()
	if err != nil {
		return err
	}

	for _, obj := range objects {
		switch obj.Type() {
		case rdb.ObjectTypeString:
			obj := obj.(rdb.StringObject)
			r.set(obj.Key(), resp.NewBulkString(obj.Value), obj.ExpiresAt())
		default:
			r.log.Warn("unknown object type", "type", obj.Type())
		}
	}

	return nil
}

func (r *Store) fsSyncer(ctx context.Context) {
	return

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

func (r *Store) Get(key string) resp.Value {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.getItemLocked(key, true)
}

func (r *Store) Set(key string, val resp.Value, exp *time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.set(key, val, exp)
}

func (r *Store) set(key string, val resp.Value, exp *time.Time) {
	r.store[key] = Item{key: key, val: val, exp: exp}
}

func (r *Store) Keys(pattern string) resp.Value {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var items []resp.Value
	for key := range r.store {
		if val := r.getItemLocked(key, true); !val.IsNull() {
			items = append(items, resp.NewBulkString(key))
		}
	}
	return resp.NewArray(items)
}

func (r *Store) getItemLocked(key string, deleteIfExpired bool) resp.Value {
	item, ok := r.store[key]
	if !ok {
		return resp.NullValue
	}

	if item.exp != nil && time.Now().UnixMicro() > item.exp.UnixMicro() {
		if deleteIfExpired {
			delete(r.store, item.key)
		}
		return resp.NullValue
	}
	return item.val
}
