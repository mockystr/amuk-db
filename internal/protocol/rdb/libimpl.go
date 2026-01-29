package rdb

import (
	"io"
	"log/slog"

	"github.com/hdt3213/rdb/model"
	"github.com/hdt3213/rdb/parser"
)

type Parser struct {
	log    *slog.Logger
	reader io.Reader
}

func NewParser(log *slog.Logger, reader io.Reader) *Parser {
	return &Parser{log: log, reader: reader}
}

func (p *Parser) Parse() ([]Object, error) {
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
