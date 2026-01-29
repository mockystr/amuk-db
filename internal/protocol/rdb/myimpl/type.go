package myimpl

import (
	"errors"
)

const (
	opcodeMetadata = 250
	opcodeResizeDB = 251
	opcodeTTLMs    = 252
	opcodeTTLSec   = 253
	opcodeSelectDB = 254
	opcodeEOF      = 255

	// There are other opcodes
)

const (
	valueTypeString = 0x00
)

const (
	encodedTypeInt8  = 0
	encodedTypeInt16 = 1
	encodedTypeInt32 = 2
	encodedTypeLzf   = 3
)

var (
	errInsufficientBuffer = errors.New("insufficient buffer")
	errCorruptedLzf       = errors.New("corrupted lzf")
)
