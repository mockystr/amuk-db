package rdb

import "time"

type Object interface {
	DBIndex() int
	Key() string
	ExpiresAt() *time.Time
	Type() string
	Size() int
}

type baseObject struct {
	db    int
	key   string
	exp   *time.Time
	size  int
	type_ string
}

func (o *baseObject) DBIndex() int          { return o.db }
func (o *baseObject) Key() string           { return o.key }
func (o *baseObject) ExpiresAt() *time.Time { return o.exp }
func (o *baseObject) Size() int             { return o.size }
func (o *baseObject) Type() string          { return o.type_ }

type StringObject struct {
	*baseObject
	Value string
}

const (
	ObjectTypeString = "string"
)
