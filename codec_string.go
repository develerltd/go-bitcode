package bitcode

import "unicode/utf8"

// encodeStrings encodes a column of string values.
// Format: lengths (via encodeLengths) + raw UTF-8 bytes (no byte packing on chars).
func encodeStrings(values []string, w *writer) {
	lengths := make([]int, len(values))
	for i, s := range values {
		lengths[i] = len(s)
	}
	encodeLengths(lengths, w)

	// Write raw UTF-8 bytes (no packing).
	for _, s := range values {
		w.WriteBytes([]byte(s))
	}
}

// decodeStrings decodes count string values from the reader.
func decodeStrings(r *reader, count int) ([]string, error) {
	if count == 0 {
		return nil, nil
	}

	lengths, totalLen, err := decodeLengths(r, count)
	if err != nil {
		return nil, err
	}

	// Read all raw bytes at once.
	rawBytes, err := r.ReadBytes(totalLen)
	if err != nil {
		return nil, err
	}

	// Split into individual strings.
	out := make([]string, count)
	offset := 0
	for i, l := range lengths {
		s := rawBytes[offset : offset+l]
		if !utf8.Valid(s) {
			return nil, ErrInvalidUTF8
		}
		out[i] = string(s)
		offset += l
	}

	return out, nil
}
