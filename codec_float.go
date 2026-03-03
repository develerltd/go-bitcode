package bitcode

import (
	"math"
)

// encodeF32s encodes a column of float32 values using Rust bitcode's f32 split encoding.
// For N floats: first 3*N mantissa bytes (bytes 0-2 of each LE f32), then N sign/exp bytes (byte 3).
func encodeF32s(values []float32, w *writer) {
	if len(values) == 0 {
		return
	}
	n := len(values)
	off := w.Grow(4 * n)
	// Write mantissa bytes (3 per float), then sign/exp bytes (1 per float).
	// Single pass: compute bits once, write both mantissa and sign/exp.
	mOff := off
	seOff := off + 3*n
	for _, v := range values {
		bits := math.Float32bits(v)
		w.buf[mOff] = byte(bits)
		w.buf[mOff+1] = byte(bits >> 8)
		w.buf[mOff+2] = byte(bits >> 16)
		w.buf[seOff] = byte(bits >> 24)
		mOff += 3
		seOff++
	}
}

// decodeF32s decodes count float32 values from the reader.
func decodeF32s(r *reader, count int) ([]float32, error) {
	if count == 0 {
		return nil, nil
	}
	// Read 4*count bytes total: first 3*count mantissa, then count sign/exp.
	totalBytes := 4 * count
	data, err := r.ReadBytes(totalBytes)
	if err != nil {
		return nil, err
	}

	mantissa := data[:3*count]
	signExp := data[3*count:]

	out := make([]float32, count)
	for i := range count {
		m0 := mantissa[i*3]
		m1 := mantissa[i*3+1]
		m2 := mantissa[i*3+2]
		se := signExp[i]
		bits := uint32(m0) | uint32(m1)<<8 | uint32(m2)<<16 | uint32(se)<<24
		out[i] = math.Float32frombits(bits)
	}
	return out, nil
}

// encodeF64s encodes a column of float64 values as u64 columns.
func encodeF64s(values []float64, w *writer) {
	uvals := make([]uint64, len(values))
	for i, v := range values {
		uvals[i] = math.Float64bits(v)
	}
	packIntsU64(uvals, w)
}

// decodeF64s decodes count float64 values from the reader.
func decodeF64s(r *reader, count int) ([]float64, error) {
	uvals, err := unpackIntsU64(r, count)
	if err != nil {
		return nil, err
	}
	out := make([]float64, len(uvals))
	for i, v := range uvals {
		out[i] = math.Float64frombits(v)
	}
	return out, nil
}
