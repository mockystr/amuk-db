package myimpl

import (
	"bufio"
	"encoding/binary"
)

type posReader struct {
	reader *bufio.Reader
	pos    int64
}

func newPosReader(reader *bufio.Reader) *posReader {
	return &posReader{
		reader: reader,
		pos:    0,
	}
}

func (r *posReader) Read(p []byte) (n int, err error) {
	r.pos += int64(len(p))
	return r.reader.Read(p)
}

func (r *posReader) ReadByte() (byte, error) {
	r.pos++
	return r.reader.ReadByte()
}

func (r *posReader) ReadU16LE(dst *uint16) error {
	var buf [2]byte
	if _, err := r.reader.Read(buf[:]); err != nil {
		return err
	}
	*dst = binary.LittleEndian.Uint16(buf[:])
	return nil
}

func (r *posReader) ReadU32LE(dst *uint32) error {
	var buf [4]byte
	if _, err := r.reader.Read(buf[:]); err != nil {
		return err
	}
	*dst = binary.LittleEndian.Uint32(buf[:])
	return nil
}

func (r *posReader) ReadU64LE(dst *uint64) error {
	var buf [8]byte
	if _, err := r.reader.Read(buf[:]); err != nil {
		return err
	}
	*dst = binary.LittleEndian.Uint64(buf[:])
	return nil
}

func (r *posReader) ReadU32BE(dst *uint32) error {
	var buf [4]byte
	if _, err := r.reader.Read(buf[:]); err != nil {
		return err
	}
	*dst = binary.BigEndian.Uint32(buf[:])
	return nil
}

func (r *posReader) ReadU64BE(dst *uint64) error {
	var buf [8]byte
	if _, err := r.reader.Read(buf[:]); err != nil {
		return err
	}
	*dst = binary.BigEndian.Uint64(buf[:])
	return nil
}
