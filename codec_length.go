package bitcode

// encodeLengths encodes a column of length values.
// Values < 255 are stored as raw bytes (packed via packBytes).
// Values >= 255 are stored as sentinel 255 + the actual value via u64 IntEncoder.
func encodeLengths(values []int, w *writer) {
	if len(values) == 0 {
		return
	}

	small := make([]byte, len(values))
	var large []uint64

	for i, v := range values {
		if v < 255 {
			small[i] = byte(v)
		} else {
			small[i] = 255
			large = append(large, uint64(v))
		}
	}

	// Pack the small bytes.
	packBytes(small, w)

	// Pack the large values as u64.
	if len(large) > 0 {
		packIntsU64(large, w)
	}
}

// decodeLengths decodes count length values from the reader.
// Returns the lengths and their sum.
func decodeLengths(r *reader, count int) ([]int, int, error) {
	if count == 0 {
		return nil, 0, nil
	}

	small, err := unpackBytes(r, count)
	if err != nil {
		return nil, 0, err
	}

	// Count how many are large (sentinel 255).
	largeCount := 0
	for _, v := range small {
		if v == 255 {
			largeCount++
		}
	}

	var large []uint64
	if largeCount > 0 {
		large, err = unpackIntsU64(r, largeCount)
		if err != nil {
			return nil, 0, err
		}
	}

	// Reconstruct lengths.
	lengths := make([]int, count)
	sum := 0
	largeIdx := 0
	for i, v := range small {
		if v == 255 {
			lengths[i] = int(large[largeIdx])
			largeIdx++
		} else {
			lengths[i] = int(v)
		}
		sum += lengths[i]
	}

	return lengths, sum, nil
}
