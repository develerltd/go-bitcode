package bitcode

import (
	"bytes"
	"testing"
)

// Test vectors from Rust bitcode test suite.

func TestPackArithmeticFactor2(t *testing.T) {
	// Factor 2: bit packing, 8 values per byte, LSB first.
	tests := []struct {
		input  []byte
		expect []byte
	}{
		{nil, nil},
		{[]byte{0}, []byte{0}},
		{[]byte{1}, []byte{1}},
		{[]byte{1, 0, 1, 0, 1, 0, 1}, []byte{0b0101_0101}},
		{[]byte{0, 1, 0, 1, 0, 1, 0}, []byte{0b0101010}}, // = 42
		{[]byte{1, 1, 1, 1, 1, 1, 1, 1}, []byte{0xFF}},
		{[]byte{0, 0, 0, 0, 0, 0, 0, 0}, []byte{0x00}},
		{[]byte{1, 0, 0, 0, 0, 0, 0, 0, 1}, []byte{0x01, 0x01}},
	}
	for i, tt := range tests {
		got := packArithmetic(tt.input, 2)
		if !bytes.Equal(got, tt.expect) {
			t.Errorf("test %d: packArithmetic(factor=2) = %v, want %v", i, got, tt.expect)
		}
		if tt.input != nil {
			unpacked := unpackArithmetic(got, len(tt.input), 2)
			if !bytes.Equal(unpacked, tt.input) {
				t.Errorf("test %d: unpackArithmetic round-trip failed: got %v", i, unpacked)
			}
		}
	}
}

func TestPackArithmeticFactor3(t *testing.T) {
	// Factor 3: 5 values per byte. Polynomial: v0 + v1*3 + v2*9 + v3*27 + v4*81
	tests := []struct {
		input  []byte
		expect byte
	}{
		{[]byte{0, 0, 0, 0, 0}, 0},
		{[]byte{1, 0, 0, 0, 0}, 1},
		{[]byte{0, 1, 0, 0, 0}, 3},
		{[]byte{2, 2, 2, 2, 2}, 2 + 2*3 + 2*9 + 2*27 + 2*81}, // = 242
	}
	for i, tt := range tests {
		got := packArithmetic(tt.input, 3)
		if len(got) != 1 || got[0] != tt.expect {
			t.Errorf("test %d: packArithmetic(factor=3) = %v, want [%d]", i, got, tt.expect)
		}
		unpacked := unpackArithmetic(got, len(tt.input), 3)
		if !bytes.Equal(unpacked, tt.input) {
			t.Errorf("test %d: unpackArithmetic round-trip failed: got %v", i, unpacked)
		}
	}
}

// TestPackBools tests bool packing via factor-2 arithmetic.
func TestPackBools(t *testing.T) {
	tests := []struct {
		input  []bool
		expect []byte
	}{
		{nil, nil},
		{[]bool{true, false, true, false, true, false, true}, []byte{0b0101_0101}},
	}
	for i, tt := range tests {
		got := packBools(tt.input)
		if !bytes.Equal(got, tt.expect) {
			t.Errorf("test %d: packBools = %v, want %v", i, got, tt.expect)
		}
	}
}

// TestPackBytesHeader tests the byte packing header encoding format.
// header = packing * 2 - (1 if hasOffset else 0)
func TestBytePackingHeader(t *testing.T) {
	tests := []struct {
		p         packing
		hasOffset bool
		header    byte
	}{
		{packing256, false, 0},
		{packing16, true, 1},
		{packing16, false, 2},
		{packing6, true, 3},
		{packing6, false, 4},
		{packing4, true, 5},
		{packing4, false, 6},
		{packing3, true, 7},
		{packing3, false, 8},
		{packing2, true, 9},
		{packing2, false, 10},
	}
	for _, tt := range tests {
		w := newWriter()
		writeBytePackingHeader(tt.p, tt.hasOffset, w)
		if w.buf[0] != tt.header {
			t.Errorf("writeBytePackingHeader(%d, %v) = %d, want %d", tt.p, tt.hasOffset, w.buf[0], tt.header)
		}

		r := newReader(w.buf)
		p, hasOffset, err := readBytePackingHeader(r)
		if err != nil {
			t.Fatal(err)
		}
		if p != tt.p || hasOffset != tt.hasOffset {
			t.Errorf("readBytePackingHeader(%d) = (%d, %v), want (%d, %v)", tt.header, p, hasOffset, tt.p, tt.hasOffset)
		}
	}
}

// TestPackI8SpecialCase tests the Rust test vector:
// pack_ints(&[0i8, -1, 0, -1, 0, -1, 0]) = [9, 0xFF, 0b1010101]
func TestPackI8SpecialCase(t *testing.T) {
	values := []int8{0, -1, 0, -1, 0, -1, 0}
	expected := []byte{9, 0xFF, 0b1010101}

	w := newWriter()
	encodeI8s(values, w)

	if !bytes.Equal(w.Bytes(), expected) {
		t.Errorf("encodeI8s([0,-1,0,-1,0,-1,0]) = %v, want %v", w.Bytes(), expected)
	}

	// Verify decode round-trip.
	r := newReader(w.Bytes())
	decoded, err := decodeI8s(r, len(values))
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range decoded {
		if v != values[i] {
			t.Errorf("decode mismatch at %d: got %d, want %d", i, v, values[i])
		}
	}
}

// TestPackIsizeSignExtension tests the Rust test vector:
// pack_ints(&[0isize, -1, 0, -1, 0, -1, 0]) = [5, 0xFF*8, 10, 0b1010101]
func TestPackIsizeSignExtension(t *testing.T) {
	values := []int64{0, -1, 0, -1, 0, -1, 0}
	expected := []byte{5, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 10, 0b1010101}

	w := newWriter()
	encodeI64s(values, w)

	if !bytes.Equal(w.Bytes(), expected) {
		t.Errorf("encodeI64s([0,-1,...]) = %v, want %v", w.Bytes(), expected)
	}

	// Verify decode round-trip.
	r := newReader(w.Bytes())
	decoded, err := decodeI64s(r, len(values))
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range decoded {
		if v != values[i] {
			t.Errorf("decode mismatch at %d: got %d, want %d", i, v, values[i])
		}
	}
}

// TestIntPackingHeader tests the int packing header encoding format.
func TestIntPackingHeader(t *testing.T) {
	// For u64 (native = _64, ordinal 1):
	// header = (packing - native) * 2 - offset
	native := intPacking64

	tests := []struct {
		p         intPacking
		hasOffset bool
		header    byte
	}{
		{intPacking64, false, 0},  // (1-1)*2 - 0 = 0
		{intPacking32, true, 1},   // (2-1)*2 - 1 = 1
		{intPacking32, false, 2},  // (2-1)*2 - 0 = 2
		{intPacking16, true, 3},   // (3-1)*2 - 1 = 3
		{intPacking16, false, 4},  // (3-1)*2 - 0 = 4
		{intPacking8, true, 5},    // (4-1)*2 - 1 = 5
		{intPacking8, false, 6},   // (4-1)*2 - 0 = 6
	}
	for _, tt := range tests {
		w := newWriter()
		writeIntPackingHeader(tt.p, native, tt.hasOffset, w)
		if w.buf[0] != tt.header {
			t.Errorf("writeIntPackingHeader(%d, %v) = %d, want %d", tt.p, tt.hasOffset, w.buf[0], tt.header)
		}

		r := newReader(w.buf)
		p, hasOffset, err := readIntPackingHeader(r, native)
		if err != nil {
			t.Fatal(err)
		}
		if p != tt.p || hasOffset != tt.hasOffset {
			t.Errorf("readIntPackingHeader(%d) = (%d, %v), want (%d, %v)", tt.header, p, hasOffset, tt.p, tt.hasOffset)
		}
	}
}

// TestPackU16Single tests that a single u16 is written raw without header.
func TestPackU16Single(t *testing.T) {
	w := newWriter()
	packIntsU16([]uint16{0x1234}, w)
	expected := []byte{0x34, 0x12} // LE
	if !bytes.Equal(w.Bytes(), expected) {
		t.Errorf("single u16 = %v, want %v", w.Bytes(), expected)
	}
}

// TestPackU64Zeros tests packing a column of zero u64 values.
func TestPackU64Zeros(t *testing.T) {
	values := make([]uint64, 10)
	w := newWriter()
	packIntsU64(values, w)

	// All zeros: max=0, basicPacking=_8, native=_64
	// Header: (_8 - _64)*2 - 0 = (4-1)*2 = 6
	// Then pack_bytes([0,0,...,0]): 10 values > 2, so header needed
	// All zeros: packing=_2 (max=0, fits in 1-bit), header = 10
	// packed with factor 2: ceil(10/8) = 2 bytes
	if w.Bytes()[0] != 6 {
		t.Errorf("u64 zeros: int header = %d, want 6", w.Bytes()[0])
	}

	// Verify round-trip.
	r := newReader(w.Bytes())
	decoded, err := unpackIntsU64(r, 10)
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range decoded {
		if v != 0 {
			t.Errorf("decode[%d] = %d, want 0", i, v)
		}
	}
}

// TestPackBytesRoundTrip tests pack/unpack bytes round-trip for various patterns.
func TestPackBytesRoundTrip(t *testing.T) {
	tests := [][]byte{
		nil,
		{42},
		{1, 2},
		{0, 0, 0, 0, 0, 0},
		{1, 1, 1, 1, 1, 1},
		{0, 255, 0, 255, 0, 255},
		{100, 101, 102, 103, 104, 105},
	}
	for i, tt := range tests {
		w := newWriter()
		packBytes(tt, w)
		r := newReader(w.Bytes())
		decoded, err := unpackBytes(r, len(tt))
		if err != nil {
			t.Fatalf("test %d: unpackBytes error: %v", i, err)
		}
		if !bytes.Equal(decoded, tt) {
			t.Errorf("test %d: round-trip mismatch: got %v, want %v", i, decoded, tt)
		}
	}
}

// TestPackIntsRoundTrip tests pack/unpack round-trip for various int types.
func TestPackIntsRoundTrip(t *testing.T) {
	t.Run("u16", func(t *testing.T) {
		tests := [][]uint16{
			nil,
			{0},
			{0xFFFF},
			{0, 1, 2, 3, 4, 5, 6, 7},
			{1000, 1001, 1002, 1003, 1004, 1005, 1006},
		}
		for i, tt := range tests {
			w := newWriter()
			packIntsU16(tt, w)
			r := newReader(w.Bytes())
			decoded, err := unpackIntsU16(r, len(tt))
			if err != nil {
				t.Fatalf("test %d: error: %v", i, err)
			}
			if len(decoded) != len(tt) {
				t.Fatalf("test %d: length mismatch", i)
			}
			for j := range tt {
				if decoded[j] != tt[j] {
					t.Errorf("test %d[%d]: got %d, want %d", i, j, decoded[j], tt[j])
				}
			}
		}
	})

	t.Run("i64", func(t *testing.T) {
		tests := [][]int64{
			nil,
			{0, 1, 2, 3, 4, 5, 6, 7},
			{-1, -2, -3, -4, -5, -6, -7},
			{0, -1, 0, -1, 0, -1, 0},
		}
		for i, tt := range tests {
			w := newWriter()
			encodeI64s(tt, w)
			r := newReader(w.Bytes())
			decoded, err := decodeI64s(r, len(tt))
			if err != nil {
				t.Fatalf("test %d: error: %v", i, err)
			}
			for j := range tt {
				if decoded[j] != tt[j] {
					t.Errorf("test %d[%d]: got %d, want %d", i, j, decoded[j], tt[j])
				}
			}
		}
	})
}
