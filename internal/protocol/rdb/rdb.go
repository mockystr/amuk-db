package rdb

import (
	"os"

	"github.com/codecrafters-io/redis-starter-go/internal/storage"
)

const (
	metadataIndicator = 0xFA
	dataIndicator     = 0xFE
	endIndicator      = 0xFF
)

func (r *storage.Store) readRDB() error {
	filePath := r.config.RdbPath()
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}

	header := make([]byte, 8)
	f.ReadAt()

	readHeader()
	readMetadata()
	readDataSection()
	readEnd()

	return
}
