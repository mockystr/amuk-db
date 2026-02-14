package resp

import (
	"bytes"
	"strconv"
)

func marshalSimple(typ Type, b []byte) ([]byte, error) {
	length := len(b) + 3
	res := make([]byte, length)
	res[0] = byte(typ)

	copy(res[1:], b)
	res[len(b)+1] = '\r'
	res[len(b)+2] = '\n'

	return res, nil
}

func marshalBulk(v Value) ([]byte, error) {
	if v.null {
		return []byte("$-1\r\n"), nil
	}

	sizeBytes := []byte(strconv.FormatInt(int64(len(v.str)), 10))
	controlBytesCount := 5
	if v.noTrailing {
		controlBytesCount = 3
	}
	res := make([]byte, controlBytesCount+len(sizeBytes)+len(v.str))

	res[0] = '$'

	copy(res[1:], sizeBytes)
	res[1+len(sizeBytes)+0] = '\r'
	res[1+len(sizeBytes)+1] = '\n'

	copy(res[1+len(sizeBytes)+2:], v.str)
	if !v.noTrailing {
		res[1+len(sizeBytes)+2+len(v.str)+0] = '\r'
		res[1+len(sizeBytes)+2+len(v.str)+1] = '\n'
	}

	return res, nil
}

func marshalArray(v Value) ([]byte, error) {
	if v.null {
		return []byte("*-1\r\n"), nil
	}
	szb := []byte(strconv.FormatInt(int64(len(v.array)), 10))

	var buf bytes.Buffer
	buf.Grow(3 + len(szb) + 16*len(v.array)) // prime the buffer
	buf.WriteByte('*')
	buf.Write(szb)
	buf.WriteByte('\r')
	buf.WriteByte('\n')
	for i := 0; i < len(v.array); i++ {
		data, err := v.array[i].marshal()
		if err != nil {
			return nil, err
		}
		buf.Write(data)
	}
	return buf.Bytes(), nil
}
