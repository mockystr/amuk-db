package resp

import (
	"bufio"
	"io"
	"strconv"
)

type Reader struct {
	inner *bufio.Reader
}

func NewReader(rd io.Reader) *Reader {
	r := &Reader{inner: bufio.NewReader(rd)}
	return r
}

func (r *Reader) ReadValue(expectTrailing bool) (Value, error) {
	var val Value

	c, err := r.inner.ReadByte()
	if err != nil {
		return NullValue, err
	}

	switch c {
	case '-', '+':
		val, err = r.readSimpleValue(c)
	case ':':
		val, err = r.readIntegerValue()
	case '$':
		val, err = r.readBulkValue(expectTrailing)
	case '*':
		val, err = r.readArrayValue()
	default:
		return NullValue, &errProtocol{"unknown first byte"}
	}

	if err == io.EOF {
		return NullValue, io.ErrUnexpectedEOF
	}
	return val, err
}

func (r *Reader) readLine() (line []byte, n int, err error) {
	for {
		b, err := r.inner.ReadBytes('\n')
		if err != nil {
			return nil, 0, err
		}
		n += len(b)
		line = append(line, b...)
		if len(line) >= 2 && line[len(line)-2] == '\r' {
			break
		}
	}
	return line[:len(line)-2], n, nil
}

func (r *Reader) readSimpleValue(typ byte) (val Value, err error) {
	var line []byte
	line, _, err = r.readLine()
	if err != nil {
		return NullValue, err
	}
	return Value{typ: Type(typ), str: line}, nil
}

func (r *Reader) readBulkValue(expectTrailing bool) (Value, error) {
	l, err := r.readInt()
	if err != nil {
		if _, ok := err.(*errProtocol); ok {
			return NullValue, &errProtocol{"invalid bulk length"}
		}
		return NullValue, err
	}
	if l < 0 {
		return Value{typ: '$', null: true}, nil
	}
	if l > 512*1024*1024 {
		return NullValue, &errProtocol{"invalid bulk length"}
	}

	length := l
	if expectTrailing {
		length += 2
	}

	b := make([]byte, length)
	_, err = io.ReadFull(r.inner, b)
	if err != nil {
		return NullValue, err
	}
	if expectTrailing && (b[l] != '\r' || b[l+1] != '\n') {
		return NullValue, &errProtocol{"invalid bulk line ending"}
	}
	return Value{typ: '$', str: b[:l]}, nil
}

func (r *Reader) readArrayValue() (Value, error) {
	l, err := r.readInt()
	if err != nil || l > 1024*1024 {
		if _, ok := err.(*errProtocol); ok {
			return NullValue, &errProtocol{"invalid array length"}
		}
		return NullValue, err
	}
	if l < 0 {
		return Value{typ: '*', null: true}, nil
	}

	var arrElement Value
	vals := make([]Value, l)
	for i := 0; i < l; i++ {
		arrElement, err = r.ReadValue(true)
		if err != nil {
			return NullValue, err
		}
		vals[i] = arrElement
	}
	return Value{typ: '*', array: vals}, nil
}

func (r *Reader) readIntegerValue() (Value, error) {
	l, err := r.readInt()
	if err != nil {
		if _, ok := err.(*errProtocol); ok {
			return NullValue, &errProtocol{"invalid integer"}
		}
		return NullValue, err
	}
	return Value{typ: ':', integer: l}, nil
}

func (r *Reader) readInt() (int, error) {
	line, _, err := r.readLine()
	if err != nil {
		return 0, err
	}
	i64, err := strconv.ParseInt(string(line), 10, 64)
	if err != nil {
		return 0, err
	}
	return int(i64), nil
}
