package rdb

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"time"
)

type Parser struct {
	log    *slog.Logger
	reader *posReader

	currentDB       int
	pendingExpireAt *time.Time
}

func NewParser(log *slog.Logger, reader io.Reader) *Parser {
	return &Parser{
		log:    log,
		reader: newPosReader(bufio.NewReaderSize(reader, 2<<10)),
	}
}

func (p *Parser) Parse() ([]Object, error) {
	objects, err := p.parse()
	if err != nil {
		if err == io.EOF {
			return objects, nil
		}
		return nil, fmt.Errorf("pos %d: %w", p.reader.pos, err)
	}
	return objects, nil
}

func (p *Parser) parse() ([]Object, error) {
	if err := p.parseHeader(); err != nil {
		return nil, err
	}

	var out []Object

	for {
		byt, err := p.reader.ReadByte()
		if err != nil {
			return nil, err
		}

		switch byt {
		case opcodeMetadata:
			key, err := p.parseString()
			if err != nil {
				return nil, err
			}
			value, err := p.parseString()
			if err != nil {
				return nil, err
			}

			p.log.Info("got metadata", "key", string(key), "value", string(value))
		case opcodeResizeDB:
			// skip this section
			if _, _, err := p.parseLength(); err != nil {
				return nil, err
			}
			if _, _, err := p.parseLength(); err != nil {
				return nil, err
			}
		case opcodeSelectDB:
			currentDBIndex, encoded, err := p.parseLength()
			if err != nil {
				return nil, err
			}
			if encoded {
				return nil, fmt.Errorf("select db can not be encoded")
			}
			p.currentDB = int(currentDBIndex)
		case opcodeTTLSec:
			var sec uint32
			if err := p.reader.ReadU32LE(&sec); err != nil {
				return nil, err
			}
			t := time.Unix(int64(sec), 0).UTC()
			p.pendingExpireAt = &t
		case opcodeTTLMs:
			var ms uint64
			if err := p.reader.ReadU64LE(&ms); err != nil {
				return nil, err
			}
			t := time.UnixMilli(int64(ms)).UTC()
			p.pendingExpireAt = &t
		case opcodeEOF:
			return out, nil
		default:
			object, err := p.parseObject(byt)
			if err != nil {
				return nil, err
			}

			p.log.Info("got object", "object", object)
			out = append(out, object)
		}
	}
}

func (p *Parser) parseHeader() error {
	// word "REDIS" + 4 bytes for version
	header := make([]byte, 9)
	if _, err := p.reader.Read(header); err != nil {
		return err
	}
	p.log.Info("got header", "header", string(header))
	return nil
}

func (p *Parser) parseObject(valType byte) (Object, error) {
	key, err := p.parseString()
	if err != nil {
		return nil, err
	}

	switch valType {
	case valueTypeString:
		value, err := p.parseString()
		if err != nil {
			return nil, err
		}
		return StringObject{
			baseObject: &baseObject{
				db:    p.currentDB,
				key:   string(key),
				exp:   p.retrievePendingExp(p.pendingExpireAt),
				size:  len(value),
				type_: ObjectTypeString,
			},
			Value: string(value),
		}, nil
	}
	return nil, errors.New("unknown type")
}

func (p *Parser) retrievePendingExp() *time.Time {
	if p.pendingExpireAt == nil {
		return nil
	}

	ret := *p.pendingExpireAt
	p.pendingExpireAt = nil
	return &ret
}

func (p *Parser) parseString() ([]byte, error) {
	n, encoded, err := p.parseLength()
	if err != nil {
		return nil, err
	}

	if !encoded {
		buf := make([]byte, n)
		if _, err := p.reader.Read(buf); err != nil {
			return nil, err
		}
		return buf, nil
	}

	encType := n

	switch encType {
	case encodedTypeInt8:
		b, err := p.reader.ReadByte()
		if err != nil {
			return nil, err
		}
		return []byte(strconv.Itoa(int(int8(b)))), nil
	case encodedTypeInt16:
		dst := new(uint16)
		if err := p.reader.ReadU16LE(dst); err != nil {
			return nil, err
		}
		return []byte(strconv.Itoa(int(*dst))), nil
	case encodedTypeInt32:
		dst := new(uint32)
		if err := p.reader.ReadU32LE(dst); err != nil {
			return nil, err
		}
		return []byte(strconv.Itoa(int(*dst))), nil
	case encodedTypeLzf:
		return p.parseLzf()
	}
	return nil, fmt.Errorf("unsupported encoded len type: %d", encType)
}

func (p *Parser) parseLength() (uint64, bool, error) {
	b, err := p.reader.ReadByte()
	if err != nil {
		return 0, false, err
	}

	top := b >> 6
	switch top {
	case 0:
		return uint64(b & 0x3F), false, nil
	case 1:
		bottom, err := p.reader.ReadByte()
		if err != nil {
			return 0, false, err
		}
		return uint64(b&0x3F)<<8 | uint64(bottom), false, nil
	case 2:
		switch b {
		case 0x80:
			dst := new(uint32)
			if err := p.reader.ReadU32BE(dst); err != nil {
				return 0, false, err
			}
			return uint64(*dst), false, nil
		case 0x81:
			dst := new(uint64)
			if err := p.reader.ReadU64BE(dst); err != nil {
				return 0, false, err
			}
			return *dst, false, nil
		}
	case 3:
		return uint64(b & 0x3F), true, nil
	default:
		return 0, false, fmt.Errorf("unsupported len type: %d", top)
	}

	return 0, false, nil
}

func (p *Parser) parseLzf() ([]byte, error) {
	clen, encoded, err := p.parseLength()
	if err != nil {
		return nil, err
	}
	if encoded {
		return nil, fmt.Errorf("lzf clen can not be encoded")
	}

	ulen, encoded, err := p.parseLength()
	if err != nil {
		return nil, err
	}
	if encoded {
		return nil, fmt.Errorf("lzf clen can not be encoded")
	}

	input := make([]byte, clen)
	if _, err := p.reader.Read(input); err != nil {
		return nil, err
	}

	output := make([]byte, ulen)

	in, out := 0, 0

	for in < len(input) {
		ctrl := int(input[in])

		if ctrl < 32 {
			ctrl++
			if in+ctrl > len(input) {
				return nil, errCorruptedLzf
			}
			if out+ctrl > len(input) {
				return nil, errInsufficientBuffer
			}

			copy(output[out:out+ctrl], input[in:in+ctrl])

			in += ctrl
			out += ctrl
		}

		length := ctrl >> 5
		if length == 7 {
			length += int(input[in])
			in++
		}

		offset := (ctrl&0x1F)<<8 - 1 - int(input[in])
		in++

		for k := 0; k < length+2; k++ {
			output[out] = output[out-offset-k]
			out++
		}
	}

	if uint64(out) != ulen {
		return nil, errCorruptedLzf
	}
	return output, nil
}
