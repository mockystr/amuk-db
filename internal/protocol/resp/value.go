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
	SequenceType     Type = '/'
)

type Value struct {
	typ        Type
	integer    int
	str        []byte
	array      []Value
	null       bool
	noTrailing bool
}

func (v Value) IsNull() bool {
	return v.null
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
	if v.typ == IntegerType {
		return v.integer
	}
	n, _ := strconv.ParseInt(v.String(), 10, 64)
	return int(n)
}

func (v Value) Array() []Value {
	if (v.typ == ArrayType || v.typ == SequenceType) && !v.null {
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
