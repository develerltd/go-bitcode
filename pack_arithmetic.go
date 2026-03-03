package bitcode

// packArithmetic packs values in [0, factor) into bytes using polynomial encoding.
// For factor F with D values per byte (D = divisor(F)), byte i encodes values [i*D .. min((i+1)*D, len)].
// Value = sum(v[j] * F^(j - i*D)) for j in [i*D, min((i+1)*D, len)).
// The last byte is zero-padded for missing high terms.
func packArithmetic(values []byte, factor int) []byte {
	if len(values) == 0 {
		return nil
	}

	switch factor {
	case 2:
		n := (len(values) + 7) / 8
		out := make([]byte, n)
		// Process full bytes of 8 values
		fullBytes := len(values) / 8
		for i := range fullBytes {
			base := i * 8
			out[i] = values[base] |
				values[base+1]<<1 |
				values[base+2]<<2 |
				values[base+3]<<3 |
				values[base+4]<<4 |
				values[base+5]<<5 |
				values[base+6]<<6 |
				values[base+7]<<7
		}
		// Handle tail
		if tail := len(values) - fullBytes*8; tail > 0 {
			var acc byte
			base := fullBytes * 8
			for j := range tail {
				acc |= values[base+j] << uint(j)
			}
			out[fullBytes] = acc
		}
		return out

	case 16:
		n := (len(values) + 1) / 2
		out := make([]byte, n)
		fullBytes := len(values) / 2
		for i := range fullBytes {
			out[i] = values[i*2] | values[i*2+1]<<4
		}
		if len(values)&1 != 0 {
			out[fullBytes] = values[len(values)-1]
		}
		return out

	default:
		d := divisor(factor)
		n := (len(values) + d - 1) / d
		out := make([]byte, n)
		for i := range n {
			start := i * d
			end := min(start+d, len(values))
			var acc byte
			// Horner's method in reverse: accumulate from high to low
			for j := end - 1; j >= start; j-- {
				acc = acc*byte(factor) + values[j]
			}
			out[i] = acc
		}
		return out
	}
}

// unpackArithmetic unpacks count values from packed bytes using polynomial encoding.
func unpackArithmetic(packed []byte, count int, factor int) []byte {
	if count == 0 {
		return nil
	}

	switch factor {
	case 2:
		out := make([]byte, count)
		fullBytes := count / 8
		for i := range fullBytes {
			v := packed[i]
			base := i * 8
			out[base] = v & 1
			out[base+1] = (v >> 1) & 1
			out[base+2] = (v >> 2) & 1
			out[base+3] = (v >> 3) & 1
			out[base+4] = (v >> 4) & 1
			out[base+5] = (v >> 5) & 1
			out[base+6] = (v >> 6) & 1
			out[base+7] = (v >> 7) & 1
		}
		if tail := count - fullBytes*8; tail > 0 {
			v := packed[fullBytes]
			base := fullBytes * 8
			for j := range tail {
				out[base+j] = (v >> uint(j)) & 1
			}
		}
		return out

	case 16:
		out := make([]byte, count)
		fullBytes := count / 2
		for i := range fullBytes {
			v := packed[i]
			out[i*2] = v & 0xF
			out[i*2+1] = v >> 4
		}
		if count&1 != 0 {
			out[count-1] = packed[fullBytes] & 0xF
		}
		return out

	default:
		d := divisor(factor)
		out := make([]byte, count)
		for i, v := range packed {
			start := i * d
			end := min(start+d, count)
			for j := start; j < end; j++ {
				out[j] = v % byte(factor)
				v /= byte(factor)
			}
		}
		return out
	}
}

// divisor returns the number of values that fit in one byte for the given factor.
func divisor(factor int) int {
	switch factor {
	case 2:
		return 8 // 2^8 = 256 fits in byte
	case 3:
		return 5 // 3^5 = 243 fits in byte
	case 4:
		return 4 // 4^4 = 256 fits in byte
	case 6:
		return 3 // 6^3 = 216 fits in byte
	case 16:
		return 2 // 16^2 = 256 fits in byte
	default:
		panic("bitcode: unsupported arithmetic factor")
	}
}

// packedLen returns the number of bytes needed to pack count values with the given factor.
func packedLen(count int, factor int) int {
	if count == 0 {
		return 0
	}
	d := divisor(factor)
	return (count + d - 1) / d
}
