package bitcode

import (
	"encoding/binary"
)

// reader is a cursor over a byte slice used during decoding.
type reader struct {
	buf []byte
	pos int
}

func newReader(data []byte) *reader {
	return &reader{buf: data}
}

// Remaining returns the number of unread bytes.
func (r *reader) Remaining() int {
	return len(r.buf) - r.pos
}

// ReadByte reads a single byte.
func (r *reader) ReadByte() (byte, error) {
	if r.pos >= len(r.buf) {
		return 0, ErrEOF
	}
	b := r.buf[r.pos]
	r.pos++
	return b, nil
}

// ReadBytes reads exactly n bytes, returning a sub-slice (not a copy).
func (r *reader) ReadBytes(n int) ([]byte, error) {
	if r.pos+n > len(r.buf) {
		return nil, ErrEOF
	}
	b := r.buf[r.pos : r.pos+n]
	r.pos += n
	return b, nil
}

// ReadUint16LE reads a little-endian uint16.
func (r *reader) ReadUint16LE() (uint16, error) {
	b, err := r.ReadBytes(2)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(b), nil
}

// ReadUint32LE reads a little-endian uint32.
func (r *reader) ReadUint32LE() (uint32, error) {
	b, err := r.ReadBytes(4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(b), nil
}

// ReadUint64LE reads a little-endian uint64.
func (r *reader) ReadUint64LE() (uint64, error) {
	b, err := r.ReadBytes(8)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint64(b), nil
}

// ReadUint128LE reads a little-endian Uint128 (lo then hi).
func (r *reader) ReadUint128LE() (Uint128, error) {
	lo, err := r.ReadUint64LE()
	if err != nil {
		return Uint128{}, err
	}
	hi, err := r.ReadUint64LE()
	if err != nil {
		return Uint128{}, err
	}
	return Uint128{Lo: lo, Hi: hi}, nil
}
