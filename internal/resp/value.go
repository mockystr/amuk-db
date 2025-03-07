package resp

import (
	"errors"
	"fmt"
	"strconv"
)

type Type byte

const (
	SimpleStringType Type = '+'
	BulkStringType   Type = '$'
	ErrorType        Type = '-'
	IntegerType      Type = ':'
	ArrayType        Type = '*'
)

type Value struct {
	typ     Type
	integer int
	str     []byte
	array   []Value
	null    bool
}

func (v Value) String() string {
	switch v.typ {
	case SimpleStringType, BulkStringType, ErrorType:
		return string(v.str)
	case IntegerType:
		return strconv.FormatInt(int64(v.integer), 10)
	case ArrayType:
		return fmt.Sprintf("%v", v.array)
	default:
		return ""
	}
}

func (v Value) Error() error {
	if v.typ == ErrorType {
		return errors.New(string(v.str))
	}
	return nil
}

func (v Value) Integer() int {
	return v.integer
}

func (v Value) Array() []Value {
	if v.typ == ArrayType && !v.null {
		return v.array
	}
	return nil
}

func (v Value) Type() Type {
	return v.typ
}

func (v Value) marshal() ([]byte, error) {
	switch v.typ {
	case '-', '+':
		return marshalSimple(v.typ, v.str)
	case ':':
		return marshalSimple(v.typ, []byte(strconv.FormatInt(int64(v.integer), 10)))
	case '$':
		return marshalBulk(v)
	case '*':
		return marshalArray(v)
	default:
		if v.typ == 0 && v.null {
			return []byte("$-1\r\n"), nil
		}
		return nil, errors.New("unknown resp type encountered")
	}
}
