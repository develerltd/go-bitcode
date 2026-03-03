package bitcode

// --- u8 / i8 encoding ---
// u8 delegates to packBytes directly (no int packing header).
// i8 uses packBytesI8 which computes min/max in signed ordering.

func encodeU8s(values []byte, w *writer) {
	packBytes(values, w)
}

func decodeU8s(r *reader, count int) ([]byte, error) {
	return unpackBytes(r, count)
}

func encodeI8s(values []int8, w *writer) {
	packBytesI8(values, w)
}

func decodeI8s(r *reader, count int) ([]int8, error) {
	bytes, err := unpackBytes(r, count)
	if err != nil {
		return nil, err
	}
	out := make([]int8, len(bytes))
	for i, b := range bytes {
		out[i] = int8(b)
	}
	return out, nil
}

// --- u16 / i16 encoding ---

func encodeU16s(values []uint16, w *writer) {
	packIntsU16(values, w)
}

func decodeU16s(r *reader, count int) ([]uint16, error) {
	return unpackIntsU16(r, count)
}

func encodeI16s(values []int16, w *writer) {
	packIntsI16(values, w)
}

func decodeI16s(r *reader, count int) ([]int16, error) {
	uvals, err := unpackIntsU16(r, count)
	if err != nil {
		return nil, err
	}
	out := make([]int16, len(uvals))
	for i, v := range uvals {
		out[i] = int16(v)
	}
	return out, nil
}

// --- u32 / i32 encoding ---

func encodeU32s(values []uint32, w *writer) {
	packIntsU32(values, w)
}

func decodeU32s(r *reader, count int) ([]uint32, error) {
	return unpackIntsU32(r, count)
}

func encodeI32s(values []int32, w *writer) {
	packIntsI32(values, w)
}

func decodeI32s(r *reader, count int) ([]int32, error) {
	uvals, err := unpackIntsU32(r, count)
	if err != nil {
		return nil, err
	}
	out := make([]int32, len(uvals))
	for i, v := range uvals {
		out[i] = int32(v)
	}
	return out, nil
}

// --- u64 / i64 encoding ---

func encodeU64s(values []uint64, w *writer) {
	packIntsU64(values, w)
}

func decodeU64s(r *reader, count int) ([]uint64, error) {
	return unpackIntsU64(r, count)
}

func encodeI64s(values []int64, w *writer) {
	packIntsI64(values, w)
}

func decodeI64s(r *reader, count int) ([]int64, error) {
	uvals, err := unpackIntsU64(r, count)
	if err != nil {
		return nil, err
	}
	out := make([]int64, len(uvals))
	for i, v := range uvals {
		out[i] = int64(v)
	}
	return out, nil
}

// --- u128 / i128 encoding ---

func encodeU128s(values []Uint128, w *writer) {
	packIntsU128(values, w)
}

func decodeU128s(r *reader, count int) ([]Uint128, error) {
	return unpackIntsU128(r, count)
}

func encodeI128s(values []Int128, w *writer) {
	uvals := make([]Uint128, len(values))
	for i, v := range values {
		uvals[i] = Uint128(v)
	}
	packIntsU128(uvals, w)
}

func decodeI128s(r *reader, count int) ([]Int128, error) {
	uvals, err := unpackIntsU128(r, count)
	if err != nil {
		return nil, err
	}
	out := make([]Int128, len(uvals))
	for i, v := range uvals {
		out[i] = Int128(v)
	}
	return out, nil
}
