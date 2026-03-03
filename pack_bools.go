package bitcode

// packBools packs booleans into bytes using direct bit manipulation (LSB first).
// Each byte holds up to 8 booleans.
func packBools(values []bool) []byte {
	if len(values) == 0 {
		return nil
	}
	n := (len(values) + 7) / 8
	out := make([]byte, n)
	for i, v := range values {
		if v {
			out[i>>3] |= 1 << (uint(i) & 7)
		}
	}
	return out
}

// unpackBools unpacks count booleans from packed bytes using direct bit extraction.
func unpackBools(packed []byte, count int) ([]bool, error) {
	if count == 0 {
		return nil, nil
	}
	out := make([]bool, count)
	for i := range out {
		if (packed[i>>3]>>(uint(i)&7))&1 != 0 {
			out[i] = true
		}
	}
	return out, nil
}
