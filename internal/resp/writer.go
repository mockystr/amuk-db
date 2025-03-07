package resp

import (
	"io"
)

type Writer struct {
	wr io.Writer
}

func NewWriter(wr io.Writer) *Writer {
	return &Writer{wr}
}

func (wr *Writer) WriteValue(v Value) error {
	b, err := v.marshal()
	if err != nil {
		return err
	}
	_, err = wr.wr.Write(b)
	return err
}

func (wr *Writer) WriteBytes(b []byte) error {
	return wr.WriteValue(Value{typ: '$', str: b})
}

func (wr *Writer) WriteSimpleString(s string) error {
	return wr.WriteValue(Value{typ: '+', str: []byte(formSingleLine(s))})
}

func (wr *Writer) WriteString(s string) error {
	return wr.WriteValue(Value{typ: '$', str: []byte(s)})
}

func (wr *Writer) WriteNull() error {
	return wr.WriteValue(Value{typ: '$', null: true})
}

func (wr *Writer) WriteError(err error) error {
	val := Value{typ: '-'}
	if err != nil {
		val.str = []byte(formSingleLine(err.Error()))
	}
	return wr.WriteValue(val)
}

func (wr *Writer) WriteInteger(i int) error {
	return wr.WriteValue(Value{typ: ':', integer: i})
}

func (wr *Writer) WriteArray(vals []Value) error {
	return wr.WriteValue(Value{typ: '*', array: vals})
}
