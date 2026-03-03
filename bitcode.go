// Package bitcode implements binary serialization compatible with the Rust
// bitcode v0.6.x library (https://github.com/SoftbearStudios/bitcode).
//
// It uses reflection and struct tags (similar to encoding/json) for encoding
// and decoding Go values into/from the bitcode binary format.
//
// # Type Mapping
//
// Go types map to Rust types as follows:
//
//   - bool → bool (bit-packed)
//   - uint8/byte → u8, int8 → i8 (byte-packed)
//   - uint16 → u16, int16 → i16 (int-packed)
//   - uint32 → u32, int32 → i32 (int-packed)
//   - uint64/uint → u64, int64/int → i64 (int-packed)
//   - float32 → f32 (3-byte mantissa + 1-byte sign/exp split)
//   - float64 → f64 (encoded as u64)
//   - string → String (length + raw UTF-8)
//   - *T → Option<T> (nil=None, non-nil=Some)
//   - []T → Vec<T> (length + columnar elements)
//   - [N]T → [T; N] (N elements, no length prefix)
//   - map[K]V → BTreeMap<K,V> (keys sorted)
//   - struct → struct (fields in declaration order)
//   - Uint128 → u128, Int128 → i128
//   - time.Duration → Duration (u64 secs, u32 nanos)
//
// # Struct Tags
//
//   - `bitcode:"-"` ignores the field entirely
//   - `bitcode:"skip"` skips encoding (zero value on decode)
package bitcode

import (
	"cmp"
	"reflect"
	"slices"
	"time"
)

// Generic fast-path helpers for Encode/Decode.

func encScalar[T any](w *writer, val T, encode func([]T, *writer)) {
	encode([]T{val}, w)
}

func encSlice[T any](w *writer, val []T, encode func([]T, *writer)) {
	n := len(val)
	encodeLengths([]int{n}, w)
	encode(val, w)
}

func encMap[K cmp.Ordered, V any](w *writer, m map[K]V, encK func([]K, *writer), encV func([]V, *writer)) {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	vals := make([]V, len(keys))
	for i, k := range keys {
		vals[i] = m[k]
	}
	n := len(m)
	encodeLengths([]int{n}, w)
	encK(keys, w)
	encV(vals, w)
}

func decScalar[T any](r *reader, ptr *T, decode func(*reader, int) ([]T, error)) error {
	if ptr == nil {
		return ErrNilPointer
	}
	vals, err := decode(r, 1)
	if err != nil {
		return err
	}
	*ptr = vals[0]
	return nil
}

func decSlice[T any](r *reader, ptr *[]T, decode func(*reader, int) ([]T, error)) error {
	if ptr == nil {
		return ErrNilPointer
	}
	lengths, _, err := decodeLengths(r, 1)
	if err != nil {
		return err
	}
	vals, err := decode(r, lengths[0])
	if err != nil {
		return err
	}
	*ptr = vals
	return nil
}

func decMap[K comparable, V any](r *reader, ptr *map[K]V, decK func(*reader, int) ([]K, error), decV func(*reader, int) ([]V, error)) error {
	if ptr == nil {
		return ErrNilPointer
	}
	lengths, _, err := decodeLengths(r, 1)
	if err != nil {
		return err
	}
	keys, err := decK(r, lengths[0])
	if err != nil {
		return err
	}
	vals, err := decV(r, lengths[0])
	if err != nil {
		return err
	}
	m := make(map[K]V, lengths[0])
	for i, k := range keys {
		m[k] = vals[i]
	}
	*ptr = m
	return nil
}

// Generic array helpers — extract typed slices from reflect.Value arrays.

func arrayToUints[T ~uint8 | ~uint16 | ~uint32 | ~uint64](rv reflect.Value) []T {
	vals := make([]T, rv.Len())
	for i := range vals {
		vals[i] = T(rv.Index(i).Uint())
	}
	return vals
}

func arrayToInts[T ~int8 | ~int16 | ~int32 | ~int64](rv reflect.Value) []T {
	vals := make([]T, rv.Len())
	for i := range vals {
		vals[i] = T(rv.Index(i).Int())
	}
	return vals
}

func arrayToFloats[T ~float32 | ~float64](rv reflect.Value) []T {
	vals := make([]T, rv.Len())
	for i := range vals {
		vals[i] = T(rv.Index(i).Float())
	}
	return vals
}

// encodeArrayDirect encodes an array value using typed codecs directly,
// bypassing the full reflection path. Returns true if handled.
func encodeArrayDirect(rv reflect.Value, w *writer) bool {
	switch rv.Type().Elem().Kind() {
	case reflect.Bool:
		vals := make([]bool, rv.Len())
		for i := range vals {
			vals[i] = rv.Index(i).Bool()
		}
		encodeBools(vals, w)
	case reflect.Uint8:
		encodeU8s(arrayToUints[byte](rv), w)
	case reflect.Int8:
		encodeI8s(arrayToInts[int8](rv), w)
	case reflect.Uint16:
		encodeU16s(arrayToUints[uint16](rv), w)
	case reflect.Int16:
		encodeI16s(arrayToInts[int16](rv), w)
	case reflect.Uint32:
		encodeU32s(arrayToUints[uint32](rv), w)
	case reflect.Int32:
		encodeI32s(arrayToInts[int32](rv), w)
	case reflect.Uint64, reflect.Uint:
		encodeU64s(arrayToUints[uint64](rv), w)
	case reflect.Int64, reflect.Int:
		encodeI64s(arrayToInts[int64](rv), w)
	case reflect.Float32:
		encodeF32s(arrayToFloats[float32](rv), w)
	case reflect.Float64:
		encodeF64s(arrayToFloats[float64](rv), w)
	case reflect.String:
		vals := make([]string, rv.Len())
		for i := range vals {
			vals[i] = rv.Index(i).String()
		}
		encodeStrings(vals, w)
	default:
		return false
	}
	return true
}

// setArrayElements copies decoded values into an array using per-element reflect.Set.
func setArrayElements[T any](arr reflect.Value, vals []T) {
	for i, v := range vals {
		arr.Index(i).Set(reflect.ValueOf(v))
	}
}

// decodeArrayDirect decodes into an array value using typed codecs directly.
// arr must be addressable (always true when obtained via reflect.ValueOf(ptr).Elem()).
func decodeArrayDirect(r *reader, arr reflect.Value) (bool, error) {
	n := arr.Len()
	switch arr.Type().Elem().Kind() {
	case reflect.Bool:
		vals, err := decodeBools(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.Uint8:
		vals, err := decodeU8s(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.Int8:
		vals, err := decodeI8s(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.Uint16:
		vals, err := decodeU16s(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.Int16:
		vals, err := decodeI16s(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.Uint32:
		vals, err := decodeU32s(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.Int32:
		vals, err := decodeI32s(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.Uint64:
		vals, err := decodeU64s(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.Int64:
		vals, err := decodeI64s(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.Uint:
		vals, err := decodeU64s(r, n)
		if err != nil {
			return true, err
		}
		for i, v := range vals {
			arr.Index(i).SetUint(v)
		}
	case reflect.Int:
		vals, err := decodeI64s(r, n)
		if err != nil {
			return true, err
		}
		for i, v := range vals {
			arr.Index(i).SetInt(v)
		}
	case reflect.Float32:
		vals, err := decodeF32s(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.Float64:
		vals, err := decodeF64s(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	case reflect.String:
		vals, err := decodeStrings(r, n)
		if err != nil {
			return true, err
		}
		setArrayElements(arr, vals)
	default:
		return false, nil
	}
	return true, nil
}

// Encode serializes a value into bitcode format.
// The value can be any supported Go type.
func Encode(v any) ([]byte, error) {
	var w writer

	switch val := v.(type) {
	case bool:
		encScalar(&w, val, encodeBools)
	case uint8:
		encScalar(&w, val, encodeU8s)
	case int8:
		encScalar(&w, val, encodeI8s)
	case uint16:
		encScalar(&w, val, encodeU16s)
	case int16:
		encScalar(&w, val, encodeI16s)
	case uint32:
		encScalar(&w, val, encodeU32s)
	case int32:
		encScalar(&w, val, encodeI32s)
	case uint64:
		encScalar(&w, val, encodeU64s)
	case int64:
		encScalar(&w, val, encodeI64s)
	case uint:
		u := uint64(val)
		encodeU64s([]uint64{u}, &w)
	case int:
		i := int64(val)
		encodeI64s([]int64{i}, &w)
	case float32:
		encScalar(&w, val, encodeF32s)
	case float64:
		encScalar(&w, val, encodeF64s)
	case string:
		encScalar(&w, val, encodeStrings)
	case Uint128:
		encScalar(&w, val, encodeU128s)
	case Int128:
		encScalar(&w, val, encodeI128s)
	case time.Duration:
		s := uint64(val / time.Second)
		n := uint32(val % time.Second)
		if n > 999999999 {
			return nil, ErrInvalidNanos
		}
		encodeU64s([]uint64{s}, &w)
		encodeU32s([]uint32{n}, &w)
	case []byte:
		encSlice(&w, val, encodeU8s)
	case []uint32:
		encSlice(&w, val, encodeU32s)
	case []int32:
		encSlice(&w, val, encodeI32s)
	case []uint64:
		encSlice(&w, val, encodeU64s)
	case []int64:
		encSlice(&w, val, encodeI64s)
	case []float32:
		encSlice(&w, val, encodeF32s)
	case []float64:
		encSlice(&w, val, encodeF64s)
	case []string:
		encSlice(&w, val, encodeStrings)
	case map[string]string:
		encMap(&w, val, encodeStrings, encodeStrings)
	case map[string]int32:
		encMap(&w, val, encodeStrings, encodeI32s)
	case map[uint32]string:
		encMap(&w, val, encodeU32s, encodeStrings)
	default:
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.Array && encodeArrayDirect(rv, &w) {
			break
		}
		if rv.Kind() == reflect.Struct {
			plan := getStructPlan(rv.Type())
			for _, fp := range plan.fields {
				if err := fp.encode(rv, &w); err != nil {
					return nil, err
				}
			}
			break
		}
		if err := encodeColumn([]reflect.Value{rv}, &w); err != nil {
			return nil, err
		}
	}

	return w.Bytes(), nil
}

// Decode deserializes bitcode data into the value pointed to by v.
// v must be a non-nil pointer.
func Decode(data []byte, v any) error {
	var r reader
	r.buf = data

	switch ptr := v.(type) {
	case *bool:
		if err := decScalar(&r, ptr, decodeBools); err != nil {
			return err
		}
	case *uint8:
		if err := decScalar(&r, ptr, decodeU8s); err != nil {
			return err
		}
	case *int8:
		if err := decScalar(&r, ptr, decodeI8s); err != nil {
			return err
		}
	case *uint16:
		if err := decScalar(&r, ptr, decodeU16s); err != nil {
			return err
		}
	case *int16:
		if err := decScalar(&r, ptr, decodeI16s); err != nil {
			return err
		}
	case *uint32:
		if err := decScalar(&r, ptr, decodeU32s); err != nil {
			return err
		}
	case *int32:
		if err := decScalar(&r, ptr, decodeI32s); err != nil {
			return err
		}
	case *uint64:
		if err := decScalar(&r, ptr, decodeU64s); err != nil {
			return err
		}
	case *int64:
		if err := decScalar(&r, ptr, decodeI64s); err != nil {
			return err
		}
	case *uint:
		if ptr == nil {
			return ErrNilPointer
		}
		vals, err := decodeU64s(&r, 1)
		if err != nil {
			return err
		}
		*ptr = uint(vals[0])
	case *int:
		if ptr == nil {
			return ErrNilPointer
		}
		vals, err := decodeI64s(&r, 1)
		if err != nil {
			return err
		}
		*ptr = int(vals[0])
	case *float32:
		if err := decScalar(&r, ptr, decodeF32s); err != nil {
			return err
		}
	case *float64:
		if err := decScalar(&r, ptr, decodeF64s); err != nil {
			return err
		}
	case *string:
		if err := decScalar(&r, ptr, decodeStrings); err != nil {
			return err
		}
	case *Uint128:
		if err := decScalar(&r, ptr, decodeU128s); err != nil {
			return err
		}
	case *Int128:
		if err := decScalar(&r, ptr, decodeI128s); err != nil {
			return err
		}
	case *time.Duration:
		if ptr == nil {
			return ErrNilPointer
		}
		secs, err := decodeU64s(&r, 1)
		if err != nil {
			return err
		}
		nanos, err := decodeU32s(&r, 1)
		if err != nil {
			return err
		}
		if nanos[0] > 999999999 {
			return ErrInvalidNanos
		}
		*ptr = time.Duration(secs[0])*time.Second + time.Duration(nanos[0])
	case *[]byte:
		if err := decSlice(&r, ptr, decodeU8s); err != nil {
			return err
		}
	case *[]uint32:
		if err := decSlice(&r, ptr, decodeU32s); err != nil {
			return err
		}
	case *[]int32:
		if err := decSlice(&r, ptr, decodeI32s); err != nil {
			return err
		}
	case *[]uint64:
		if err := decSlice(&r, ptr, decodeU64s); err != nil {
			return err
		}
	case *[]int64:
		if err := decSlice(&r, ptr, decodeI64s); err != nil {
			return err
		}
	case *[]float32:
		if err := decSlice(&r, ptr, decodeF32s); err != nil {
			return err
		}
	case *[]float64:
		if err := decSlice(&r, ptr, decodeF64s); err != nil {
			return err
		}
	case *[]string:
		if err := decSlice(&r, ptr, decodeStrings); err != nil {
			return err
		}
	case *map[string]string:
		if err := decMap(&r, ptr, decodeStrings, decodeStrings); err != nil {
			return err
		}
	case *map[string]int32:
		if err := decMap(&r, ptr, decodeStrings, decodeI32s); err != nil {
			return err
		}
	case *map[uint32]string:
		if err := decMap(&r, ptr, decodeU32s, decodeStrings); err != nil {
			return err
		}
	default:
		rv := reflect.ValueOf(v)
		if rv.Kind() != reflect.Ptr {
			return ErrNotPointer
		}
		if rv.IsNil() {
			return ErrNilPointer
		}

		elem := rv.Elem()

		if elem.Kind() == reflect.Array {
			if handled, err := decodeArrayDirect(&r, elem); handled {
				if err != nil {
					return err
				}
				break
			}
		}

		if elem.Kind() == reflect.Struct {
			plan := getStructPlan(elem.Type())
			for _, fp := range plan.fields {
				if err := fp.decode(&r, elem); err != nil {
					return err
				}
			}
			break
		}

		t := elem.Type()

		values, err := decodeColumn(&r, 1, t)
		if err != nil {
			return err
		}

		if len(values) > 0 {
			elem.Set(values[0])
		}
	}

	if r.Remaining() > 0 {
		return ErrTrailingBytes
	}

	return nil
}
