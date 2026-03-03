package bitcode

// Packing levels for byte packing, ordered by compression ratio.
// The ordinal values match the Rust Packing enum:
//
//	_256 = 0 (raw bytes, no compression)
//	_16  = 1 (4-bit nibble packing)
//	_6   = 2 (arithmetic factor 6)
//	_4   = 3 (arithmetic factor 4)
//	_3   = 4 (arithmetic factor 3)
//	_2   = 5 (1-bit packing)
type packing uint8

const (
	packing256 packing = 0 // raw bytes
	packing16  packing = 1 // 4-bit nibbles (factor 16)
	packing6   packing = 2 // arithmetic factor 6
	packing4   packing = 3 // arithmetic factor 4
	packing3   packing = 4 // arithmetic factor 3
	packing2   packing = 5 // 1-bit (factor 2)
)

// packingFromMaxValue returns the tightest packing level that can represent maxVal.
func packingFromMaxValue(maxVal byte) packing {
	switch {
	case maxVal <= 1:
		return packing2
	case maxVal == 2:
		return packing3
	case maxVal == 3:
		return packing4
	case maxVal <= 5:
		return packing6
	case maxVal <= 15:
		return packing16
	default:
		return packing256
	}
}

// factor returns the arithmetic factor for this packing level.
func (p packing) factor() int {
	switch p {
	case packing2:
		return 2
	case packing3:
		return 3
	case packing4:
		return 4
	case packing6:
		return 6
	case packing16:
		return 16
	case packing256:
		return 256
	default:
		panic("bitcode: invalid packing level")
	}
}

// writeBytePackingHeader writes the packing header byte.
// Format: packing_ordinal * 2 - (1 if hasOffset else 0).
// packing256 with offset is unrepresentable (would underflow).
func writeBytePackingHeader(p packing, hasOffset bool, w *writer) {
	header := byte(p) * 2
	if hasOffset {
		header -= 1
	}
	w.WriteByte(header)
}

// readBytePackingHeader reads a packing header byte and returns the packing level and offset flag.
func readBytePackingHeader(r *reader) (packing, bool, error) {
	v, err := r.ReadByte()
	if err != nil {
		return 0, false, err
	}
	// div_ceil(v, 2)
	pOrd := (v + 1) / 2
	hasOffset := v&1 != 0
	if pOrd > 5 {
		return 0, false, &InvalidPackingError{Header: v}
	}
	return packing(pOrd), hasOffset, nil
}

// packBytes packs a slice of u8 bytes using histogram-based compression.
// For len <= 2, bytes are written raw without any packing header.
func packBytes(values []byte, w *writer) {
	packBytesTyped(values, false, w)
}

// packBytesI8 packs a slice of bytes that originated from i8 values.
// The signed origin matters: if any value was negative (>= 128 as u8),
// basic_packing is forced to _256, allowing the offset optimization to work
// via wrapping arithmetic.
func packBytesI8(values []int8, w *writer) {
	if len(values) == 0 {
		return
	}
	if len(values) <= 2 {
		for _, v := range values {
			w.WriteByte(byte(v))
		}
		return
	}

	// Compute min/max using signed comparison.
	minSigned, maxSigned := values[0], values[0]
	for _, v := range values[1:] {
		if v < minSigned {
			minSigned = v
		}
		if v > maxSigned {
			maxSigned = v
		}
	}

	// Determine basic_packing: if all non-negative, use u8 max; otherwise _256.
	var basicPacking packing
	if minSigned >= 0 {
		basicPacking = packingFromMaxValue(byte(maxSigned))
	} else {
		basicPacking = packing256
	}

	minU8 := byte(minSigned)
	maxU8 := byte(maxSigned)
	uBytes := make([]byte, len(values))
	for i, v := range values {
		uBytes[i] = byte(v)
	}

	packBytesUnsigned(uBytes, basicPacking, minU8, maxU8, w)
}

// packBytesTyped packs u8 bytes. The isSigned flag is unused for u8 (always false).
func packBytesTyped(values []byte, _ bool, w *writer) {
	if len(values) <= 2 {
		w.WriteBytes(values)
		return
	}

	minVal, maxVal := values[0], values[0]
	for _, v := range values[1:] {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	basicPacking := packingFromMaxValue(maxVal)
	packBytesUnsigned(values, basicPacking, minVal, maxVal, w)
}

// packBytesUnsigned is the core byte packing logic after min/max and basicPacking are determined.
func packBytesUnsigned(values []byte, basicPacking packing, minVal, maxVal byte, w *writer) {
	// Check if wrapping subtraction of min improves packing.
	offsetRange := maxVal - minVal // wrapping subtraction (Go uint8 wraps naturally)
	offsetPacking := packingFromMaxValue(offsetRange)

	if offsetPacking > basicPacking && len(values) > 5 {
		// Use offset packing.
		writeBytePackingHeader(offsetPacking, true, w)
		w.WriteByte(minVal)
		adjusted := make([]byte, len(values))
		for i, v := range values {
			adjusted[i] = v - minVal // wrapping subtraction
		}
		packBytesWithPacking(adjusted, offsetPacking, w)
	} else {
		writeBytePackingHeader(basicPacking, false, w)
		packBytesWithPacking(values, basicPacking, w)
	}
}

// packBytesWithPacking packs bytes using the specified packing level.
func packBytesWithPacking(values []byte, p packing, w *writer) {
	if p == packing256 {
		w.WriteBytes(values)
		return
	}
	packed := packArithmetic(values, p.factor())
	w.WriteBytes(packed)
}

// unpackBytes unpacks count bytes from the reader.
// For count <= 2, reads raw bytes. Otherwise reads header + optional offset + packed data.
func unpackBytes(r *reader, count int) ([]byte, error) {
	if count == 0 {
		return nil, nil
	}
	if count <= 2 {
		data, err := r.ReadBytes(count)
		if err != nil {
			return nil, err
		}
		// Return a copy since callers may need to modify the data.
		out := make([]byte, count)
		copy(out, data)
		return out, nil
	}

	p, hasOffset, err := readBytePackingHeader(r)
	if err != nil {
		return nil, err
	}

	var offset byte
	if hasOffset {
		offset, err = r.ReadByte()
		if err != nil {
			return nil, err
		}
	}

	values, err := unpackBytesWithPacking(r, count, p)
	if err != nil {
		return nil, err
	}

	if hasOffset {
		for i := range values {
			values[i] += offset // wrapping add
		}
	}

	return values, nil
}

// unpackBytesWithPacking unpacks count bytes using the specified packing level.
func unpackBytesWithPacking(r *reader, count int, p packing) ([]byte, error) {
	if p == packing256 {
		data, err := r.ReadBytes(count)
		if err != nil {
			return nil, err
		}
		out := make([]byte, count)
		copy(out, data)
		return out, nil
	}
	factor := p.factor()
	pCount := packedLen(count, factor)
	packed, err := r.ReadBytes(pCount)
	if err != nil {
		return nil, err
	}
	return unpackArithmetic(packed, count, factor), nil
}

// packBytesLessThan packs byte values that are known to be in [0, n).
// No header byte is written — the packing level is determined statically from n.
func packBytesLessThan(n int, values []byte, w *writer) {
	if n <= 1 || len(values) == 0 {
		return
	}
	p := packingFromMaxValue(byte(n - 1))
	packBytesWithPacking(values, p, w)
}

// unpackBytesLessThan unpacks count byte values that are known to be in [0, n).
// No header byte is read — the packing level is determined statically from n.
func unpackBytesLessThan(n int, r *reader, count int) ([]byte, error) {
	if n <= 1 || count == 0 {
		return make([]byte, count), nil
	}
	p := packingFromMaxValue(byte(n - 1))
	return unpackBytesWithPacking(r, count, p)
}

// InvalidPackingError is returned when a packing header is invalid.
type InvalidPackingError struct {
	Header byte
}

func (e *InvalidPackingError) Error() string {
	return "bitcode: invalid packing header"
}
