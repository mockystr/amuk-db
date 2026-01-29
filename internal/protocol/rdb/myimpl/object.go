package myimpl

import "time"

type Object interface {
	DBIndex() int
	Key() string
	ExpiresAt() *time.Time
	Type() string
	Size() int
}

type BaseObject struct {
	db    int
	key   string
	exp   *time.Time
	size  int
	type_ string
}

func (o *BaseObject) DBIndex() int          { return o.db }
func (o *BaseObject) Key() string           { return o.key }
func (o *BaseObject) ExpiresAt() *time.Time { return o.exp }
func (o *BaseObject) Size() int             { return o.size }
func (o *BaseObject) Type() string          { return o.type_ }

type StringObject struct {
	*BaseObject
	Value string
}

const (
	ObjectTypeString = "string"
)
