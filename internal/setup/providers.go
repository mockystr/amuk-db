package setup

import (
	"log/slog"
	"path"

	"github.com/codecrafters-io/redis-starter-go/internal/storage"
)

func createStore(log *slog.Logger, config *Config) *storage.Store {
	return storage.New(
		log,
		storage.WithRDBPath(path.Join(config.RDB.Dir, config.RDB.FileName)),
	)
}
