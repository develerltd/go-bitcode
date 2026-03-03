package bitcode

import "encoding/binary"

// IntPacking represents the reduced integer width for packing.
// Ordinals match the Rust IntPacking enum:
//
//	_128 = 0, _64 = 1, _32 = 2, _16 = 3, _8 = 4
type intPacking uint8

const (
	intPacking128 intPacking = 0
	intPacking64  intPacking = 1
	intPacking32  intPacking = 2
	intPacking16  intPacking = 3
	intPacking8   intPacking = 4
)

// nativePacking returns the native (maximum) packing for the given unsigned type width.
func nativePacking(typeBytes int) intPacking {
	switch typeBytes {
	case 2:
		return intPacking16
	case 4:
		return intPacking32
	case 8:
		return intPacking64
	case 16:
		return intPacking128
	default:
		panic("bitcode: unsupported int width")
	}
}

// intPackingForMaxU128 returns the tightest IntPacking for the given max unsigned value.
func intPackingForMaxU128(v Uint128) intPacking {
	if v.Hi != 0 {
		return intPacking128
	}
	return intPackingForMaxU64(v.Lo)
}

func intPackingForMaxU64(v uint64) intPacking {
	if v > 0xFFFFFFFF {
		return intPacking64
	}
	return intPackingForMaxU32(uint32(v))
}

func intPackingForMaxU32(v uint32) intPacking {
	if v > 0xFFFF {
		return intPacking32
	}
	return intPackingForMaxU16(uint16(v))
}

func intPackingForMaxU16(v uint16) intPacking {
	if v > 0xFF {
		return intPacking16
	}
	return intPacking8
}

// writeIntPackingHeader writes the int packing header byte.
// Format: (packing_ordinal - native_ordinal) * 2 - (1 if hasOffset else 0).
func writeIntPackingHeader(p intPacking, native intPacking, hasOffset bool, w *writer) {
	header := byte(p-native) * 2
	if hasOffset {
		header -= 1
	}
	w.WriteByte(header)
}

// readIntPackingHeader reads an int packing header byte for a type with the given native packing.
func readIntPackingHeader(r *reader, native intPacking) (intPacking, bool, error) {
	v, err := r.ReadByte()
	if err != nil {
		return 0, false, err
	}
	// div_ceil(v, 2) + native
	pOrd := intPacking((v+1)/2) + native
	hasOffset := v&1 != 0
	if pOrd > intPacking8 {
		return 0, false, &InvalidPackingError{Header: v}
	}
	return pOrd, hasOffset, nil
}

// skipIntPacking returns true if a single value of this type skips the packing header.
func skipIntPacking(typeBytes int, count int) bool {
	if typeBytes == 1 {
		return true // u8 uses pack_bytes, not pack_ints
	}
	if count == 0 {
		return true
	}
	return typeBytes == 2 && count == 1 // single u16 skips header
}

// --- u16 packing ---

func packIntsU16(values []uint16, w *writer) {
	if len(values) == 0 {
		return
	}
	if len(values) == 1 {
		w.WriteUint16LE(values[0])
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

	basicPacking := intPackingForMaxU16(maxVal)
	native := nativePacking(2)

	packIntsSizedUnsignedU16(values, w, basicPacking, native, minVal, maxVal)
}

func packIntsI16(values []int16, w *writer) {
	if len(values) == 0 {
		return
	}
	if len(values) == 1 {
		w.WriteUint16LE(uint16(values[0]))
		return
	}

	// Single pass: compute min/max and convert signed→unsigned simultaneously.
	minSigned, maxSigned := values[0], values[0]
	uvals := make([]uint16, len(values))
	uvals[0] = uint16(values[0])
	for i, v := range values[1:] {
		if v < minSigned {
			minSigned = v
		}
		if v > maxSigned {
			maxSigned = v
		}
		uvals[i+1] = uint16(v)
	}

	native := nativePacking(2)
	var basicPacking intPacking
	if minSigned >= 0 {
		basicPacking = intPackingForMaxU16(uint16(maxSigned))
	} else {
		basicPacking = native
	}

	packIntsSizedUnsignedU16(uvals, w, basicPacking, native, uint16(minSigned), uint16(maxSigned))
}

func packIntsSizedUnsignedU16(values []uint16, w *writer, basicPacking, native intPacking, minVal, maxVal uint16) {
	offsetRange := maxVal - minVal
	offsetPacking := intPackingForMaxU16(offsetRange)

	if offsetPacking > basicPacking && len(values) > 5 {
		writeIntPackingHeader(offsetPacking, native, true, w)
		w.WriteUint16LE(minVal)
		adjusted := make([]uint16, len(values))
		for i, v := range values {
			adjusted[i] = v - minVal
		}
		packU16WithPacking(adjusted, offsetPacking, w)
	} else {
		writeIntPackingHeader(basicPacking, native, false, w)
		packU16WithPacking(values, basicPacking, w)
	}
}

func unpackIntsU16(r *reader, count int) ([]uint16, error) {
	if count == 0 {
		return nil, nil
	}
	if count == 1 {
		v, err := r.ReadUint16LE()
		if err != nil {
			return nil, err
		}
		return []uint16{v}, nil
	}
	native := nativePacking(2)
	return unpackIntsSizedUnsignedU16(r, count, native)
}

func unpackIntsSizedUnsignedU16(r *reader, count int, native intPacking) ([]uint16, error) {
	p, hasOffset, err := readIntPackingHeader(r, native)
	if err != nil {
		return nil, err
	}

	var minVal uint16
	if hasOffset {
		minVal, err = r.ReadUint16LE()
		if err != nil {
			return nil, err
		}
	}

	values, err := unpackU16WithPacking(r, count, p)
	if err != nil {
		return nil, err
	}

	if hasOffset {
		for i := range values {
			values[i] += minVal
		}
	}

	return values, nil
}

// --- u32 packing ---

func packIntsU32(values []uint32, w *writer) {
	if len(values) == 0 {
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

	basicPacking := intPackingForMaxU32(maxVal)
	native := nativePacking(4)

	packIntsSizedUnsignedU32(values, w, basicPacking, native, minVal, maxVal)
}

func packIntsI32(values []int32, w *writer) {
	if len(values) == 0 {
		return
	}

	// Single pass: compute min/max and convert signed→unsigned simultaneously.
	minSigned, maxSigned := values[0], values[0]
	uvals := make([]uint32, len(values))
	uvals[0] = uint32(values[0])
	for i, v := range values[1:] {
		if v < minSigned {
			minSigned = v
		}
		if v > maxSigned {
			maxSigned = v
		}
		uvals[i+1] = uint32(v)
	}

	native := nativePacking(4)
	var basicPacking intPacking
	if minSigned >= 0 {
		basicPacking = intPackingForMaxU32(uint32(maxSigned))
	} else {
		basicPacking = native
	}

	packIntsSizedUnsignedU32(uvals, w, basicPacking, native, uint32(minSigned), uint32(maxSigned))
}

func packIntsSizedUnsignedU32(values []uint32, w *writer, basicPacking, native intPacking, minVal, maxVal uint32) {
	offsetRange := maxVal - minVal
	offsetPacking := intPackingForMaxU32(offsetRange)

	if offsetPacking > basicPacking && len(values) > 5 {
		writeIntPackingHeader(offsetPacking, native, true, w)
		w.WriteUint32LE(minVal)
		adjusted := make([]uint32, len(values))
		for i, v := range values {
			adjusted[i] = v - minVal
		}
		packU32WithPacking(adjusted, offsetPacking, w)
	} else {
		writeIntPackingHeader(basicPacking, native, false, w)
		packU32WithPacking(values, basicPacking, w)
	}
}

func unpackIntsU32(r *reader, count int) ([]uint32, error) {
	if count == 0 {
		return nil, nil
	}
	native := nativePacking(4)
	return unpackIntsSizedUnsignedU32(r, count, native)
}

func unpackIntsSizedUnsignedU32(r *reader, count int, native intPacking) ([]uint32, error) {
	p, hasOffset, err := readIntPackingHeader(r, native)
	if err != nil {
		return nil, err
	}

	var minVal uint32
	if hasOffset {
		minVal, err = r.ReadUint32LE()
		if err != nil {
			return nil, err
		}
	}

	values, err := unpackU32WithPacking(r, count, p)
	if err != nil {
		return nil, err
	}

	if hasOffset {
		for i := range values {
			values[i] += minVal
		}
	}

	return values, nil
}

// --- u64 packing ---

func packIntsU64(values []uint64, w *writer) {
	if len(values) == 0 {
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

	basicPacking := intPackingForMaxU64(maxVal)
	native := nativePacking(8)

	packIntsSizedUnsignedU64(values, w, basicPacking, native, minVal, maxVal)
}

func packIntsI64(values []int64, w *writer) {
	if len(values) == 0 {
		return
	}

	// Single pass: compute min/max and convert signed→unsigned simultaneously.
	minSigned, maxSigned := values[0], values[0]
	uvals := make([]uint64, len(values))
	uvals[0] = uint64(values[0])
	for i, v := range values[1:] {
		if v < minSigned {
			minSigned = v
		}
		if v > maxSigned {
			maxSigned = v
		}
		uvals[i+1] = uint64(v)
	}

	native := nativePacking(8)
	var basicPacking intPacking
	if minSigned >= 0 {
		basicPacking = intPackingForMaxU64(uint64(maxSigned))
	} else {
		basicPacking = native
	}

	packIntsSizedUnsignedU64(uvals, w, basicPacking, native, uint64(minSigned), uint64(maxSigned))
}

func packIntsSizedUnsignedU64(values []uint64, w *writer, basicPacking, native intPacking, minVal, maxVal uint64) {
	offsetRange := maxVal - minVal
	offsetPacking := intPackingForMaxU64(offsetRange)

	if offsetPacking > basicPacking && len(values) > 5 {
		writeIntPackingHeader(offsetPacking, native, true, w)
		w.WriteUint64LE(minVal)
		adjusted := make([]uint64, len(values))
		for i, v := range values {
			adjusted[i] = v - minVal
		}
		packU64WithPacking(adjusted, offsetPacking, w)
	} else {
		writeIntPackingHeader(basicPacking, native, false, w)
		packU64WithPacking(values, basicPacking, w)
	}
}

func unpackIntsU64(r *reader, count int) ([]uint64, error) {
	if count == 0 {
		return nil, nil
	}
	native := nativePacking(8)
	return unpackIntsSizedUnsignedU64(r, count, native)
}

func unpackIntsSizedUnsignedU64(r *reader, count int, native intPacking) ([]uint64, error) {
	p, hasOffset, err := readIntPackingHeader(r, native)
	if err != nil {
		return nil, err
	}

	var minVal uint64
	if hasOffset {
		minVal, err = r.ReadUint64LE()
		if err != nil {
			return nil, err
		}
	}

	values, err := unpackU64WithPacking(r, count, p)
	if err != nil {
		return nil, err
	}

	if hasOffset {
		for i := range values {
			values[i] += minVal
		}
	}

	return values, nil
}

// --- u128 packing ---

func packIntsU128(values []Uint128, w *writer) {
	if len(values) == 0 {
		return
	}

	minVal, maxVal := values[0], values[0]
	for _, v := range values[1:] {
		if uint128Less(v, minVal) {
			minVal = v
		}
		if uint128Less(maxVal, v) {
			maxVal = v
		}
	}

	basicPacking := intPackingForMaxU128(maxVal)
	native := nativePacking(16)

	packIntsSizedUnsignedU128(values, w, basicPacking, native, minVal, maxVal)
}

func packIntsSizedUnsignedU128(values []Uint128, w *writer, basicPacking, native intPacking, minVal, maxVal Uint128) {
	offsetRange := uint128Sub(maxVal, minVal)
	offsetPacking := intPackingForMaxU128(offsetRange)

	if offsetPacking > basicPacking && len(values) > 5 {
		writeIntPackingHeader(offsetPacking, native, true, w)
		w.WriteUint128LE(minVal)
		adjusted := make([]Uint128, len(values))
		for i, v := range values {
			adjusted[i] = uint128Sub(v, minVal)
		}
		packU128WithPacking(adjusted, offsetPacking, w)
	} else {
		writeIntPackingHeader(basicPacking, native, false, w)
		packU128WithPacking(values, basicPacking, w)
	}
}

func unpackIntsU128(r *reader, count int) ([]Uint128, error) {
	if count == 0 {
		return nil, nil
	}
	native := nativePacking(16)
	return unpackIntsSizedUnsignedU128(r, count, native)
}

func unpackIntsSizedUnsignedU128(r *reader, count int, native intPacking) ([]Uint128, error) {
	p, hasOffset, err := readIntPackingHeader(r, native)
	if err != nil {
		return nil, err
	}

	var minVal Uint128
	if hasOffset {
		minVal, err = r.ReadUint128LE()
		if err != nil {
			return nil, err
		}
	}

	values, err := unpackU128WithPacking(r, count, p)
	if err != nil {
		return nil, err
	}

	if hasOffset {
		for i := range values {
			values[i] = uint128Add(values[i], minVal)
		}
	}

	return values, nil
}

// --- Width-specific packing ---

func packU16WithPacking(values []uint16, p intPacking, w *writer) {
	switch p {
	case intPacking16:
		off := w.Grow(len(values) * 2)
		for i, v := range values {
			binary.LittleEndian.PutUint16(w.buf[off+i*2:], v)
		}
	case intPacking8:
		bytes := make([]byte, len(values))
		for i, v := range values {
			bytes[i] = byte(v)
		}
		packBytes(bytes, w)
	default:
		panic("bitcode: invalid packing for u16")
	}
}

func unpackU16WithPacking(r *reader, count int, p intPacking) ([]uint16, error) {
	switch p {
	case intPacking16:
		data, err := r.ReadBytes(count * 2)
		if err != nil {
			return nil, err
		}
		out := make([]uint16, count)
		for i := range out {
			out[i] = binary.LittleEndian.Uint16(data[i*2:])
		}
		return out, nil
	case intPacking8:
		bytes, err := unpackBytes(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]uint16, count)
		for i, b := range bytes {
			out[i] = uint16(b)
		}
		return out, nil
	default:
		return nil, &InvalidPackingError{}
	}
}

func packU32WithPacking(values []uint32, p intPacking, w *writer) {
	switch p {
	case intPacking32:
		off := w.Grow(len(values) * 4)
		for i, v := range values {
			binary.LittleEndian.PutUint32(w.buf[off+i*4:], v)
		}
	case intPacking16:
		off := w.Grow(len(values) * 2)
		for i, v := range values {
			binary.LittleEndian.PutUint16(w.buf[off+i*2:], uint16(v))
		}
	case intPacking8:
		bytes := make([]byte, len(values))
		for i, v := range values {
			bytes[i] = byte(v)
		}
		packBytes(bytes, w)
	default:
		panic("bitcode: invalid packing for u32")
	}
}

func unpackU32WithPacking(r *reader, count int, p intPacking) ([]uint32, error) {
	switch p {
	case intPacking32:
		data, err := r.ReadBytes(count * 4)
		if err != nil {
			return nil, err
		}
		out := make([]uint32, count)
		for i := range out {
			out[i] = binary.LittleEndian.Uint32(data[i*4:])
		}
		return out, nil
	case intPacking16:
		data, err := r.ReadBytes(count * 2)
		if err != nil {
			return nil, err
		}
		out := make([]uint32, count)
		for i := range out {
			out[i] = uint32(binary.LittleEndian.Uint16(data[i*2:]))
		}
		return out, nil
	case intPacking8:
		bytes, err := unpackBytes(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]uint32, count)
		for i, b := range bytes {
			out[i] = uint32(b)
		}
		return out, nil
	default:
		return nil, &InvalidPackingError{}
	}
}

func packU64WithPacking(values []uint64, p intPacking, w *writer) {
	switch p {
	case intPacking64:
		off := w.Grow(len(values) * 8)
		for i, v := range values {
			binary.LittleEndian.PutUint64(w.buf[off+i*8:], v)
		}
	case intPacking32:
		off := w.Grow(len(values) * 4)
		for i, v := range values {
			binary.LittleEndian.PutUint32(w.buf[off+i*4:], uint32(v))
		}
	case intPacking16:
		off := w.Grow(len(values) * 2)
		for i, v := range values {
			binary.LittleEndian.PutUint16(w.buf[off+i*2:], uint16(v))
		}
	case intPacking8:
		bytes := make([]byte, len(values))
		for i, v := range values {
			bytes[i] = byte(v)
		}
		packBytes(bytes, w)
	default:
		panic("bitcode: invalid packing for u64")
	}
}

func unpackU64WithPacking(r *reader, count int, p intPacking) ([]uint64, error) {
	switch p {
	case intPacking64:
		data, err := r.ReadBytes(count * 8)
		if err != nil {
			return nil, err
		}
		out := make([]uint64, count)
		for i := range out {
			out[i] = binary.LittleEndian.Uint64(data[i*8:])
		}
		return out, nil
	case intPacking32:
		data, err := r.ReadBytes(count * 4)
		if err != nil {
			return nil, err
		}
		out := make([]uint64, count)
		for i := range out {
			out[i] = uint64(binary.LittleEndian.Uint32(data[i*4:]))
		}
		return out, nil
	case intPacking16:
		data, err := r.ReadBytes(count * 2)
		if err != nil {
			return nil, err
		}
		out := make([]uint64, count)
		for i := range out {
			out[i] = uint64(binary.LittleEndian.Uint16(data[i*2:]))
		}
		return out, nil
	case intPacking8:
		bytes, err := unpackBytes(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]uint64, count)
		for i, b := range bytes {
			out[i] = uint64(b)
		}
		return out, nil
	default:
		return nil, &InvalidPackingError{}
	}
}

func packU128WithPacking(values []Uint128, p intPacking, w *writer) {
	switch p {
	case intPacking128:
		off := w.Grow(len(values) * 16)
		for i, v := range values {
			binary.LittleEndian.PutUint64(w.buf[off+i*16:], v.Lo)
			binary.LittleEndian.PutUint64(w.buf[off+i*16+8:], v.Hi)
		}
	case intPacking64:
		off := w.Grow(len(values) * 8)
		for i, v := range values {
			binary.LittleEndian.PutUint64(w.buf[off+i*8:], v.Lo)
		}
	case intPacking32:
		off := w.Grow(len(values) * 4)
		for i, v := range values {
			binary.LittleEndian.PutUint32(w.buf[off+i*4:], uint32(v.Lo))
		}
	case intPacking16:
		off := w.Grow(len(values) * 2)
		for i, v := range values {
			binary.LittleEndian.PutUint16(w.buf[off+i*2:], uint16(v.Lo))
		}
	case intPacking8:
		bytes := make([]byte, len(values))
		for i, v := range values {
			bytes[i] = byte(v.Lo)
		}
		packBytes(bytes, w)
	}
}

func unpackU128WithPacking(r *reader, count int, p intPacking) ([]Uint128, error) {
	switch p {
	case intPacking128:
		data, err := r.ReadBytes(count * 16)
		if err != nil {
			return nil, err
		}
		out := make([]Uint128, count)
		for i := range out {
			out[i] = Uint128{
				Lo: binary.LittleEndian.Uint64(data[i*16:]),
				Hi: binary.LittleEndian.Uint64(data[i*16+8:]),
			}
		}
		return out, nil
	case intPacking64:
		data, err := r.ReadBytes(count * 8)
		if err != nil {
			return nil, err
		}
		out := make([]Uint128, count)
		for i := range out {
			out[i] = Uint128{Lo: binary.LittleEndian.Uint64(data[i*8:])}
		}
		return out, nil
	case intPacking32:
		data, err := r.ReadBytes(count * 4)
		if err != nil {
			return nil, err
		}
		out := make([]Uint128, count)
		for i := range out {
			out[i] = Uint128{Lo: uint64(binary.LittleEndian.Uint32(data[i*4:]))}
		}
		return out, nil
	case intPacking16:
		data, err := r.ReadBytes(count * 2)
		if err != nil {
			return nil, err
		}
		out := make([]Uint128, count)
		for i := range out {
			out[i] = Uint128{Lo: uint64(binary.LittleEndian.Uint16(data[i*2:]))}
		}
		return out, nil
	case intPacking8:
		bytes, err := unpackBytes(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]Uint128, count)
		for i, b := range bytes {
			out[i] = Uint128{Lo: uint64(b)}
		}
		return out, nil
	default:
		return nil, &InvalidPackingError{}
	}
}

// --- Uint128 helpers ---

func uint128Less(a, b Uint128) bool {
	return a.Hi < b.Hi || (a.Hi == b.Hi && a.Lo < b.Lo)
}

func uint128Sub(a, b Uint128) Uint128 {
	lo := a.Lo - b.Lo
	hi := a.Hi - b.Hi
	if a.Lo < b.Lo {
		hi-- // borrow
	}
	return Uint128{Lo: lo, Hi: hi}
}

func uint128Add(a, b Uint128) Uint128 {
	lo := a.Lo + b.Lo
	hi := a.Hi + b.Hi
	if lo < a.Lo {
		hi++ // carry
	}
	return Uint128{Lo: lo, Hi: hi}
}
