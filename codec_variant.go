package bitcode

// encodeVariants encodes variant discriminants for an enum with numVariants total variants.
// Uses packBytesLessThan(numVariants, discriminants).
func encodeVariants(numVariants int, discriminants []byte, w *writer) {
	packBytesLessThan(numVariants, discriminants, w)
}

// decodeVariants decodes count variant discriminants for an enum with numVariants total variants.
// Returns the discriminants and a histogram (count per variant).
func decodeVariants(numVariants int, r *reader, count int) (discriminants []byte, histogram []int, err error) {
	if numVariants <= 1 || count == 0 {
		return make([]byte, count), make([]int, numVariants), nil
	}

	discriminants, err = unpackBytesLessThan(numVariants, r, count)
	if err != nil {
		return nil, nil, err
	}

	// Build histogram and validate.
	histogram = make([]int, numVariants)
	for _, d := range discriminants {
		if int(d) >= numVariants {
			return nil, nil, &InvalidVariantError{Index: d, MaxCount: numVariants}
		}
		histogram[d]++
	}

	return discriminants, histogram, nil
}
