package bitcode

import (
	"fmt"
	"reflect"
	"time"
)

// decodeColumn decodes a column of count values of the given type.
func decodeColumn(r *reader, count int, t reflect.Type) ([]reflect.Value, error) {
	if count == 0 {
		return nil, nil
	}

	// Check for special types first.
	switch t {
	case durationType:
		return decodeDurations(r, count)
	case reflect.TypeOf(Uint128{}):
		vals, err := decodeU128s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil
	case reflect.TypeOf(Int128{}):
		vals, err := decodeI128s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil
	}

	switch t.Kind() {
	case reflect.Bool:
		vals, err := decodeBools(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil

	case reflect.Uint8:
		vals, err := decodeU8s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil

	case reflect.Int8:
		vals, err := decodeI8s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil

	case reflect.Uint16:
		vals, err := decodeU16s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil

	case reflect.Int16:
		vals, err := decodeI16s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil

	case reflect.Uint32:
		vals, err := decodeU32s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil

	case reflect.Int32:
		vals, err := decodeI32s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil

	case reflect.Uint64, reflect.Uint:
		vals, err := decodeU64s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			if t.Kind() == reflect.Uint {
				out[i] = reflect.ValueOf(uint(v))
			} else {
				out[i] = reflect.ValueOf(v)
			}
		}
		return out, nil

	case reflect.Int64, reflect.Int:
		vals, err := decodeI64s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			if t.Kind() == reflect.Int {
				out[i] = reflect.ValueOf(int(v))
			} else {
				out[i] = reflect.ValueOf(v)
			}
		}
		return out, nil

	case reflect.Float32:
		vals, err := decodeF32s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil

	case reflect.Float64:
		vals, err := decodeF64s(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil

	case reflect.String:
		vals, err := decodeStrings(r, count)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, v := range vals {
			out[i] = reflect.ValueOf(v)
		}
		return out, nil

	case reflect.Ptr:
		elemType := t.Elem()
		return decodeOptions(r, count, elemType, func(r *reader, n int) ([]reflect.Value, error) {
			return decodeColumn(r, n, elemType)
		})

	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return decodeByteSlices(r, count)
		}
		return decodeSlices(r, count, t)

	case reflect.Array:
		return decodeArrays(r, count, t)

	case reflect.Map:
		return decodeMaps(r, count, t)

	case reflect.Struct:
		return decodeStructs(r, count, t)

	case reflect.Interface:
		if t.Implements(reflect.TypeOf((*Enum)(nil)).Elem()) {
			return decodeEnums(r, count, t)
		}
		return nil, &UnsupportedTypeError{Type: t.String()}

	default:
		return nil, &UnsupportedTypeError{Type: t.String()}
	}
}

// decodeByteSlices decodes []byte slices.
func decodeByteSlices(r *reader, count int) ([]reflect.Value, error) {
	lengths, _, err := decodeLengths(r, count)
	if err != nil {
		return nil, err
	}

	totalLen := 0
	for _, l := range lengths {
		totalLen += l
	}

	allBytes, err := decodeU8s(r, totalLen)
	if err != nil {
		return nil, err
	}

	out := make([]reflect.Value, count)
	offset := 0
	for i, l := range lengths {
		s := make([]byte, l)
		copy(s, allBytes[offset:offset+l])
		out[i] = reflect.ValueOf(s)
		offset += l
	}
	return out, nil
}

// decodeSlices decodes []T slices.
func decodeSlices(r *reader, count int, t reflect.Type) ([]reflect.Value, error) {
	lengths, totalLen, err := decodeLengths(r, count)
	if err != nil {
		return nil, err
	}

	elemType := t.Elem()
	allElements, err := decodeColumn(r, totalLen, elemType)
	if err != nil {
		return nil, err
	}

	out := make([]reflect.Value, count)
	offset := 0
	for i, l := range lengths {
		s := reflect.MakeSlice(t, l, l)
		for j := range l {
			s.Index(j).Set(allElements[offset+j])
		}
		out[i] = s
		offset += l
	}
	return out, nil
}

// decodeArrays decodes [N]T arrays.
func decodeArrays(r *reader, count int, t reflect.Type) ([]reflect.Value, error) {
	n := t.Len()
	elemType := t.Elem()
	totalElements := n * count

	allElements, err := decodeColumn(r, totalElements, elemType)
	if err != nil {
		return nil, err
	}

	out := make([]reflect.Value, count)
	for i := range count {
		arr := reflect.New(t).Elem()
		for j := range n {
			arr.Index(j).Set(allElements[i*n+j])
		}
		out[i] = arr
	}
	return out, nil
}

// decodeMaps decodes map[K]V.
func decodeMaps(r *reader, count int, t reflect.Type) ([]reflect.Value, error) {
	lengths, totalLen, err := decodeLengths(r, count)
	if err != nil {
		return nil, err
	}

	keyType := t.Key()
	valType := t.Elem()

	allKeys, err := decodeColumn(r, totalLen, keyType)
	if err != nil {
		return nil, err
	}
	allVals, err := decodeColumn(r, totalLen, valType)
	if err != nil {
		return nil, err
	}

	out := make([]reflect.Value, count)
	offset := 0
	for i, l := range lengths {
		m := reflect.MakeMapWithSize(t, l)
		for j := range l {
			m.SetMapIndex(allKeys[offset+j], allVals[offset+j])
		}
		out[i] = m
		offset += l
	}
	return out, nil
}

// decodeStructs decodes struct values.
func decodeStructs(r *reader, count int, t reflect.Type) ([]reflect.Value, error) {
	fields := structFields(t)

	// Pre-allocate result structs.
	out := make([]reflect.Value, count)
	for i := range count {
		out[i] = reflect.New(t).Elem()
	}

	for _, fi := range fields {
		if fi.skip {
			continue // Skip fields default to zero.
		}
		fieldType := t.Field(fi.index).Type
		fieldValues, err := decodeColumn(r, count, fieldType)
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", fi.name, err)
		}
		for i, fv := range fieldValues {
			out[i].Field(fi.index).Set(fv)
		}
	}

	return out, nil
}

// decodeDurations decodes time.Duration values from (u64 secs, u32 nanos).
func decodeDurations(r *reader, count int) ([]reflect.Value, error) {
	secs, err := decodeU64s(r, count)
	if err != nil {
		return nil, err
	}
	nanos, err := decodeU32s(r, count)
	if err != nil {
		return nil, err
	}

	out := make([]reflect.Value, count)
	for i := range count {
		n := nanos[i]
		if n > 999999999 {
			return nil, ErrInvalidNanos
		}
		d := time.Duration(secs[i])*time.Second + time.Duration(n)
		out[i] = reflect.ValueOf(d)
	}
	return out, nil
}

// decodeEnums decodes interface values as Rust enum variants.
func decodeEnums(r *reader, count int, ifaceType reflect.Type) ([]reflect.Value, error) {
	reg := getEnumRegistry(ifaceType)
	if reg == nil {
		return nil, fmt.Errorf("bitcode: enum type %s not registered", ifaceType)
	}

	numVariants := len(reg.variants)
	if numVariants == 0 {
		if count > 0 {
			return nil, fmt.Errorf("bitcode: zero-variant enum with non-zero count")
		}
		return nil, nil
	}

	if numVariants == 1 {
		variantType := reg.variants[0]
		innerValues, err := decodeColumn(r, count, variantType)
		if err != nil {
			return nil, err
		}
		out := make([]reflect.Value, count)
		for i, iv := range innerValues {
			out[i] = iv
		}
		return out, nil
	}

	discriminants, histogram, err := decodeVariants(numVariants, r, count)
	if err != nil {
		return nil, err
	}

	// Decode each variant's values.
	variantValues := make([][]reflect.Value, numVariants)
	for varIdx := range numVariants {
		if histogram[varIdx] > 0 {
			variantType := reg.variants[varIdx]
			vals, err := decodeColumn(r, histogram[varIdx], variantType)
			if err != nil {
				return nil, fmt.Errorf("variant %d: %w", varIdx, err)
			}
			variantValues[varIdx] = vals
		}
	}

	// Reconstruct in original order.
	variantIdx := make([]int, numVariants) // current index per variant
	out := make([]reflect.Value, count)
	for i, d := range discriminants {
		vi := int(d)
		out[i] = variantValues[vi][variantIdx[vi]]
		variantIdx[vi]++
	}

	return out, nil
}
