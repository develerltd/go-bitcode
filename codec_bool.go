package bitcode

// encodeBools encodes a column of boolean values.
func encodeBools(values []bool, w *writer) {
	packed := packBools(values)
	w.WriteBytes(packed)
}

// decodeBools decodes count boolean values from the reader.
func decodeBools(r *reader, count int) ([]bool, error) {
	if count == 0 {
		return nil, nil
	}
	packedCount := packedLen(count, 2)
	packed, err := r.ReadBytes(packedCount)
	if err != nil {
		return nil, err
	}
	return unpackBools(packed, count)
}
