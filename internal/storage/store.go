package storage

import (
	"errors"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/rdb"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/rdb/myimpl"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Store struct {
	*options

	log   *slog.Logger
	store map[string]Item
	mu    sync.RWMutex
}

type Item struct {
	key string
	val resp.Value
	exp *time.Time
}

func New(log *slog.Logger, opts ...Option) *Store {
	o := defaultOptions()
	for _, opt := range opts {
		opt(&o)
	}

	return &Store{
		options: &o,

		log:   log,
		store: make(map[string]Item),
	}
}

func (r *Store) Initialize() error {
	f, err := os.Open(r.rdbPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			r.log.Warn("rdb file does not exist", "path", r.rdbPath)
			return nil
		}
		return err
	}
	defer func() {
		if err := f.Close(); err != nil {
			r.log.Warn("failed to close rdb file", "path", r.rdbPath)
		}
	}()

	rdbParser := rdb.NewParser(r.log, f)
	objects, err := rdbParser.Parse()
	if err != nil {
		return err
	}

	for _, obj := range objects {
		switch obj.GetType() {
		case myimpl.ObjectTypeString:
			obj := obj.(*rdb.StringObject)
			r.set(obj.GetKey(), resp.NewBulkString(string(obj.Value)), obj.GetExpiration())
		default:
			r.log.Warn("unknown object type", "type", obj.GetType())
		}
	}

	return nil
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
