package rdb

import (
	"io"
	"log/slog"

	"github.com/hdt3213/rdb/core"
	"github.com/hdt3213/rdb/encoder"
	"github.com/hdt3213/rdb/model"
	"github.com/hdt3213/rdb/parser"
)

type Decoder struct {
	log    *slog.Logger
	reader io.Reader
}

func NewDecoder(log *slog.Logger, reader io.Reader) *Decoder {
	return &Decoder{log: log, reader: reader}
}

func (p *Decoder) Parse() ([]Object, error) {
	var objects []Object
	decoder := parser.NewDecoder(p.reader)
	err := decoder.Parse(func(object model.RedisObject) bool {
		objects = append(objects, object)
		return true
	})
	if err != nil {
		return nil, err
	}
	return objects, nil
}

type Encoder struct {
	internal *encoder.Encoder
}

func NewEncoder(writer io.Writer) *Encoder {
	return &Encoder{
		internal: encoder.NewEncoder(writer),
	}
}

func (e *Encoder) WriteHeader() error {
	return e.internal.WriteHeader()
}

func (e *Encoder) WriteDBHeader(dbIndex uint, keyCount, ttlCount uint64) error {
	return e.internal.WriteDBHeader(dbIndex, keyCount, ttlCount)
}

func (e *Encoder) WriteEnd() error {
	return e.internal.WriteEnd()
}

func (e *Encoder) WriteStringObject(key string, value []byte, ttl *uint64) error {
	var options []interface{}
	if ttl != nil {
		options = append(options, core.WithTTL(*ttl))
	}
	return e.internal.WriteStringObject(key, value, options...)
}
