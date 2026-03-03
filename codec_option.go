package bitcode

import "reflect"

// encodeOptions encodes a column of pointer values as Option<T>.
// nil = None (discriminant 0), non-nil = Some (discriminant 1).
// Format: discriminants via packBytesLessThan<2> + inner values for the Some variants.
func encodeOptions(values []reflect.Value, w *writer, encodeInner func([]reflect.Value, *writer)) {
	if len(values) == 0 {
		return
	}

	// Collect discriminants.
	discriminants := make([]byte, len(values))
	var someValues []reflect.Value
	for i, v := range values {
		if v.IsNil() {
			discriminants[i] = 0
		} else {
			discriminants[i] = 1
			someValues = append(someValues, v.Elem())
		}
	}

	// Encode discriminants.
	encodeVariants(2, discriminants, w)

	// Encode the Some values.
	if len(someValues) > 0 {
		encodeInner(someValues, w)
	}
}

// decodeOptions decodes count Option<T> values from the reader.
// Returns reflect.Values where nil pointers are None and non-nil are Some.
func decodeOptions(r *reader, count int, elemType reflect.Type, decodeInner func(*reader, int) ([]reflect.Value, error)) ([]reflect.Value, error) {
	if count == 0 {
		return nil, nil
	}

	discriminants, histogram, err := decodeVariants(2, r, count)
	if err != nil {
		return nil, err
	}

	someCount := histogram[1]

	// Decode Some values.
	var someValues []reflect.Value
	if someCount > 0 {
		someValues, err = decodeInner(r, someCount)
		if err != nil {
			return nil, err
		}
	}

	// Reconstruct pointer values.
	ptrType := reflect.PointerTo(elemType)
	out := make([]reflect.Value, count)
	someIdx := 0
	for i, d := range discriminants {
		if d == 0 {
			out[i] = reflect.Zero(ptrType)
		} else {
			ptr := reflect.New(elemType)
			ptr.Elem().Set(someValues[someIdx])
			someIdx++
			out[i] = ptr
		}
	}

	return out, nil
}
