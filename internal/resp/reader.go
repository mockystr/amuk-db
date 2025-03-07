package resp

import (
	"bufio"
	"io"
	"strconv"
)

type Reader struct {
	rd *bufio.Reader
}

func NewReader(rd io.Reader) *Reader {
	r := &Reader{rd: bufio.NewReader(rd)}
	return r
}

func (rd *Reader) ReadValue() (Value, error) {
	var val Value

	c, err := rd.rd.ReadByte()
	if err != nil {
		return nullValue, err
	}

	switch c {
	case '-', '+':
		val, err = rd.readSimpleValue(c)
	case ':':
		val, err = rd.readIntegerValue()
	case '$':
		val, err = rd.readBulkValue()
	case '*':
		val, err = rd.readArrayValue()
	default:
		return nullValue, &errProtocol{"unknown first byte"}
	}

	if err == io.EOF {
		return nullValue, io.ErrUnexpectedEOF
	}
	return val, err
}

func (rd *Reader) readLine() (line []byte, n int, err error) {
	for {
		b, err := rd.rd.ReadBytes('\n')
		if err != nil {
			return nil, 0, err
		}
		//fmt.Println(string(b))
		n += len(b)
		line = append(line, b...)
		if len(line) >= 2 && line[len(line)-2] == '\r' {
			break
		}
	}
	return line[:len(line)-2], n, nil
}

func (rd *Reader) readSimpleValue(typ byte) (val Value, err error) {
	var line []byte
	line, _, err = rd.readLine()
	if err != nil {
		return nullValue, err
	}
	return Value{typ: Type(typ), str: line}, nil
}

func (rd *Reader) readBulkValue() (Value, error) {
	l, err := rd.readInt()
	if err != nil {
		if _, ok := err.(*errProtocol); ok {
			return nullValue, &errProtocol{"invalid bulk length"}
		}
		return nullValue, err
	}
	if l < 0 {
		return Value{typ: '$', null: true}, nil
	}
	if l > 512*1024*1024 {
		return nullValue, &errProtocol{"invalid bulk length"}
	}

	b := make([]byte, l+2)
	_, err = io.ReadFull(rd.rd, b)
	if err != nil {
		return nullValue, err
	}
	if b[l] != '\r' || b[l+1] != '\n' {
		return nullValue, &errProtocol{"invalid bulk line ending"}
	}
	return Value{typ: '$', str: b[:l]}, nil
}

func (rd *Reader) readArrayValue() (Value, error) {
	l, err := rd.readInt()
	if err != nil || l > 1024*1024 {
		if _, ok := err.(*errProtocol); ok {
			return nullValue, &errProtocol{"invalid array length"}
		}
		return nullValue, err
	}
	if l < 0 {
		return Value{typ: '*', null: true}, nil
	}

	var arrElement Value
	vals := make([]Value, l)
	for i := 0; i < l; i++ {
		arrElement, err = rd.ReadValue()
		if err != nil {
			return nullValue, err
		}
		vals[i] = arrElement
	}
	return Value{typ: '*', array: vals}, nil
}

func (rd *Reader) readIntegerValue() (Value, error) {
	l, err := rd.readInt()
	if err != nil {
		if _, ok := err.(*errProtocol); ok {
			return nullValue, &errProtocol{"invalid integer"}
		}
		return nullValue, err
	}
	return Value{typ: ':', integer: l}, nil
}

func (rd *Reader) readInt() (int, error) {
	line, _, err := rd.readLine()
	if err != nil {
		return 0, err
	}
	i64, err := strconv.ParseInt(string(line), 10, 64)
	if err != nil {
		return 0, err
	}
	return int(i64), nil
}
