package bitcode

// writer is a growing byte buffer used during encoding.
type writer struct {
	buf []byte
}

func newWriter() *writer {
	return &writer{}
}

// Bytes returns the accumulated bytes.
func (w *writer) Bytes() []byte {
	return w.buf
}

// Len returns the current length.
func (w *writer) Len() int {
	return len(w.buf)
}

// Grow extends the buffer by n zero bytes and returns the starting offset.
// Callers can then write directly into buf[offset:offset+n].
func (w *writer) Grow(n int) int {
	off := len(w.buf)
	w.buf = append(w.buf, make([]byte, n)...)
	return off
}

// WriteByte appends a single byte.
func (w *writer) WriteByte(b byte) {
	w.buf = append(w.buf, b)
}

// WriteBytes appends a byte slice.
func (w *writer) WriteBytes(b []byte) {
	w.buf = append(w.buf, b...)
}

// WriteString appends a string's bytes without []byte conversion allocation.
func (w *writer) WriteString(s string) {
	w.buf = append(w.buf, s...)
}

// WriteUint16LE appends a uint16 in little-endian order.
func (w *writer) WriteUint16LE(v uint16) {
	w.buf = append(w.buf, byte(v), byte(v>>8))
}

// WriteUint32LE appends a uint32 in little-endian order.
func (w *writer) WriteUint32LE(v uint32) {
	w.buf = append(w.buf, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
}

// WriteUint64LE appends a uint64 in little-endian order.
func (w *writer) WriteUint64LE(v uint64) {
	w.buf = append(w.buf, byte(v), byte(v>>8), byte(v>>16), byte(v>>24),
		byte(v>>32), byte(v>>40), byte(v>>48), byte(v>>56))
}

// WriteUint128LE appends a Uint128 in little-endian order (lo first, then hi).
func (w *writer) WriteUint128LE(v Uint128) {
	w.WriteUint64LE(v.Lo)
	w.WriteUint64LE(v.Hi)
}
