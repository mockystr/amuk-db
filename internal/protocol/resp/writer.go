package resp

import (
	"io"
)

type Writer struct {
	writer io.Writer
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{writer}
}

func (w *Writer) WriteValue(v Value) error {
	b, err := v.marshal()
	if err != nil {
		return err
	}
	_, err = w.writer.Write(b)
	return err
}

func (w *Writer) WriteBytes(b []byte) error {
	return w.WriteValue(Value{typ: '$', str: b})
}

func (w *Writer) WriteSimpleString(s string) error {
	return w.WriteValue(Value{typ: '+', str: []byte(formSingleLine(s))})
}

func (w *Writer) WriteString(s string) error {
	return w.WriteValue(Value{typ: '$', str: []byte(s)})
}

func (w *Writer) WriteNull() error {
	return w.WriteValue(Value{typ: '$', null: true})
}

func (w *Writer) WriteError(err error) error {
	val := Value{typ: '-'}
	if err != nil {
		val.str = []byte(formSingleLine(err.Error()))
	}
	return w.WriteValue(val)
}

func (w *Writer) WriteInteger(i int) error {
	return w.WriteValue(Value{typ: ':', integer: i})
}

func (w *Writer) WriteArray(vals []Value) error {
	return w.WriteValue(Value{typ: '*', array: vals})
}
