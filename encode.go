package bitcode

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"time"
)

var durationType = reflect.TypeOf(time.Duration(0))

// encodeColumn encodes a column of count values of the same type.
// All values must have the same reflect.Type.
func encodeColumn(values []reflect.Value, w *writer) error {
	if len(values) == 0 {
		return nil
	}

	t := values[0].Type()

	// Check for special types first.
	switch t {
	case durationType:
		return encodeDurations(values, w)
	}

	// Check for Uint128/Int128.
	switch t {
	case reflect.TypeOf(Uint128{}):
		vals := make([]Uint128, len(values))
		for i, v := range values {
			vals[i] = v.Interface().(Uint128)
		}
		encodeU128s(vals, w)
		return nil
	case reflect.TypeOf(Int128{}):
		vals := make([]Int128, len(values))
		for i, v := range values {
			vals[i] = v.Interface().(Int128)
		}
		encodeI128s(vals, w)
		return nil
	}

	switch t.Kind() {
	case reflect.Bool:
		bools := make([]bool, len(values))
		for i, v := range values {
			bools[i] = v.Bool()
		}
		encodeBools(bools, w)
		return nil

	case reflect.Uint8:
		bytes := make([]byte, len(values))
		for i, v := range values {
			bytes[i] = byte(v.Uint())
		}
		encodeU8s(bytes, w)
		return nil

	case reflect.Int8:
		vals := make([]int8, len(values))
		for i, v := range values {
			vals[i] = int8(v.Int())
		}
		encodeI8s(vals, w)
		return nil

	case reflect.Uint16:
		vals := make([]uint16, len(values))
		for i, v := range values {
			vals[i] = uint16(v.Uint())
		}
		encodeU16s(vals, w)
		return nil

	case reflect.Int16:
		vals := make([]int16, len(values))
		for i, v := range values {
			vals[i] = int16(v.Int())
		}
		encodeI16s(vals, w)
		return nil

	case reflect.Uint32:
		vals := make([]uint32, len(values))
		for i, v := range values {
			vals[i] = uint32(v.Uint())
		}
		encodeU32s(vals, w)
		return nil

	case reflect.Int32:
		vals := make([]int32, len(values))
		for i, v := range values {
			vals[i] = int32(v.Int())
		}
		encodeI32s(vals, w)
		return nil

	case reflect.Uint64, reflect.Uint:
		vals := make([]uint64, len(values))
		for i, v := range values {
			vals[i] = v.Uint()
		}
		encodeU64s(vals, w)
		return nil

	case reflect.Int64, reflect.Int:
		vals := make([]int64, len(values))
		for i, v := range values {
			vals[i] = v.Int()
		}
		encodeI64s(vals, w)
		return nil

	case reflect.Float32:
		vals := make([]float32, len(values))
		for i, v := range values {
			vals[i] = float32(v.Float())
		}
		encodeF32s(vals, w)
		return nil

	case reflect.Float64:
		vals := make([]float64, len(values))
		for i, v := range values {
			vals[i] = v.Float()
		}
		encodeF64s(vals, w)
		return nil

	case reflect.String:
		strs := make([]string, len(values))
		for i, v := range values {
			strs[i] = v.String()
		}
		encodeStrings(strs, w)
		return nil

	case reflect.Ptr:
		encodeOptions(values, w, func(someVals []reflect.Value, w *writer) {
			if err := encodeColumn(someVals, w); err != nil {
				panic(fmt.Sprintf("bitcode: encode option inner: %v", err))
			}
		})
		return nil

	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			// []byte is encoded as Vec<u8>: length + raw bytes (with byte packing).
			return encodeByteSlices(values, w)
		}
		return encodeSlices(values, w)

	case reflect.Array:
		return encodeArrays(values, w)

	case reflect.Map:
		return encodeMaps(values, w)

	case reflect.Struct:
		return encodeStructs(values, w)

	case reflect.Interface:
		// Check if it's an Enum.
		if t.Implements(reflect.TypeOf((*Enum)(nil)).Elem()) {
			return encodeEnums(values, w)
		}
		return &UnsupportedTypeError{Type: t.String()}

	default:
		return &UnsupportedTypeError{Type: t.String()}
	}
}

// encodeByteSlices encodes []byte slices as Vec<u8>.
func encodeByteSlices(values []reflect.Value, w *writer) error {
	lengths := make([]int, len(values))
	total := 0
	for i, v := range values {
		lengths[i] = v.Len()
		total += lengths[i]
	}
	encodeLengths(lengths, w)

	// Collect all bytes into a single slice and pack them.
	allBytes := make([]byte, 0, total)
	for _, v := range values {
		allBytes = append(allBytes, v.Bytes()...)
	}
	encodeU8s(allBytes, w)
	return nil
}

// encodeSlices encodes []T slices as Vec<T>.
// Format: lengths + all elements as a single column.
func encodeSlices(values []reflect.Value, w *writer) error {
	lengths := make([]int, len(values))
	total := 0
	for i, v := range values {
		lengths[i] = v.Len()
		total += lengths[i]
	}
	encodeLengths(lengths, w)

	// Collect all elements into a single column.
	allElements := make([]reflect.Value, 0, total)
	for _, v := range values {
		for j := range v.Len() {
			allElements = append(allElements, v.Index(j))
		}
	}

	return encodeColumn(allElements, w)
}

// encodeArrays encodes [N]T arrays.
// Like slices but no length prefix; column of N*count elements.
func encodeArrays(values []reflect.Value, w *writer) error {
	if len(values) == 0 {
		return nil
	}
	n := values[0].Type().Len()
	allElements := make([]reflect.Value, 0, len(values)*n)
	for _, v := range values {
		for j := range n {
			allElements = append(allElements, v.Index(j))
		}
	}
	return encodeColumn(allElements, w)
}

// encodeMaps encodes map[K]V as BTreeMap<K,V>.
// Format: lengths + sorted keys column + values column.
func encodeMaps(values []reflect.Value, w *writer) error {
	lengths := make([]int, len(values))
	total := 0
	for i, v := range values {
		lengths[i] = v.Len()
		total += lengths[i]
	}
	encodeLengths(lengths, w)

	// Collect all key-value pairs, sorted by key.
	allKeys := make([]reflect.Value, 0, total)
	allVals := make([]reflect.Value, 0, total)
	for _, v := range values {
		keys := v.MapKeys()
		sortMapKeys(keys)
		for _, k := range keys {
			allKeys = append(allKeys, k)
			allVals = append(allVals, v.MapIndex(k))
		}
	}

	// Encode keys column, then values column.
	if err := encodeColumn(allKeys, w); err != nil {
		return err
	}
	return encodeColumn(allVals, w)
}

// sortMapKeys sorts reflect.Values in the order that matches Rust BTreeMap's Ord.
func sortMapKeys(keys []reflect.Value) {
	if len(keys) == 0 {
		return
	}
	sort.Slice(keys, func(i, j int) bool {
		return compareValues(keys[i], keys[j]) < 0
	})
}

// compareValues compares two reflect.Values for ordering.
func compareValues(a, b reflect.Value) int {
	switch a.Kind() {
	case reflect.Bool:
		ab, bb := a.Bool(), b.Bool()
		if ab == bb {
			return 0
		}
		if !ab {
			return -1
		}
		return 1

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		ai, bi := a.Int(), b.Int()
		if ai < bi {
			return -1
		}
		if ai > bi {
			return 1
		}
		return 0

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		au, bu := a.Uint(), b.Uint()
		if au < bu {
			return -1
		}
		if au > bu {
			return 1
		}
		return 0

	case reflect.Float32:
		af := float32(a.Float())
		bf := float32(b.Float())
		return compareFloat32(af, bf)

	case reflect.Float64:
		return compareFloat64(a.Float(), b.Float())

	case reflect.String:
		as, bs := a.String(), b.String()
		if as < bs {
			return -1
		}
		if as > bs {
			return 1
		}
		return 0

	default:
		// Fallback: compare by formatted string.
		as := fmt.Sprint(a.Interface())
		bs := fmt.Sprint(b.Interface())
		if as < bs {
			return -1
		}
		if as > bs {
			return 1
		}
		return 0
	}
}

func compareFloat32(a, b float32) int {
	// Match Rust's total ordering for f32.
	ai := math.Float32bits(a)
	bi := math.Float32bits(b)
	// Convert to sign-magnitude ordering: flip all bits for negatives, flip sign bit for positives.
	if ai&(1<<31) != 0 {
		ai = ^ai
	} else {
		ai ^= 1 << 31
	}
	if bi&(1<<31) != 0 {
		bi = ^bi
	} else {
		bi ^= 1 << 31
	}
	if ai < bi {
		return -1
	}
	if ai > bi {
		return 1
	}
	return 0
}

func compareFloat64(a, b float64) int {
	ai := math.Float64bits(a)
	bi := math.Float64bits(b)
	if ai&(1<<63) != 0 {
		ai = ^ai
	} else {
		ai ^= 1 << 63
	}
	if bi&(1<<63) != 0 {
		bi = ^bi
	} else {
		bi ^= 1 << 63
	}
	if ai < bi {
		return -1
	}
	if ai > bi {
		return 1
	}
	return 0
}

// encodeStructs encodes a column of struct values.
// Each field is encoded as its own column across all struct instances.
func encodeStructs(values []reflect.Value, w *writer) error {
	if len(values) == 0 {
		return nil
	}
	t := values[0].Type()
	fields := structFields(t)

	for _, fi := range fields {
		if fi.skip {
			continue // Skip fields are not encoded.
		}
		fieldValues := make([]reflect.Value, len(values))
		for i, v := range values {
			fieldValues[i] = v.Field(fi.index)
		}
		if err := encodeColumn(fieldValues, w); err != nil {
			return fmt.Errorf("field %s: %w", fi.name, err)
		}
	}
	return nil
}

// encodeDurations encodes time.Duration values as (u64 secs, u32 nanos).
func encodeDurations(values []reflect.Value, w *writer) error {
	secs := make([]uint64, len(values))
	nanos := make([]uint32, len(values))
	for i, v := range values {
		d := time.Duration(v.Int())
		s := uint64(d / time.Second)
		n := uint32(d % time.Second)
		if n > 999999999 {
			return ErrInvalidNanos
		}
		secs[i] = s
		nanos[i] = n
	}
	encodeU64s(secs, w)
	encodeU32s(nanos, w)
	return nil
}

// encodeEnums encodes interface values as Rust enum variants.
// Requires prior registration via RegisterEnum.
func encodeEnums(values []reflect.Value, w *writer) error {
	if len(values) == 0 {
		return nil
	}

	ifaceType := values[0].Type()
	reg := getEnumRegistry(ifaceType)
	if reg == nil {
		return fmt.Errorf("bitcode: enum type %s not registered (call RegisterEnum)", ifaceType)
	}

	numVariants := len(reg.variants)

	// Single variant: no discriminant encoding needed.
	if numVariants <= 1 {
		if numVariants == 1 {
			// Encode all values' fields.
			concreteValues := make([]reflect.Value, len(values))
			for i, v := range values {
				concreteValues[i] = v.Elem()
			}
			return encodeColumn(concreteValues, w)
		}
		return nil
	}

	// Collect discriminants.
	discriminants := make([]byte, len(values))
	for i, v := range values {
		concrete := v.Elem()
		enum, ok := concrete.Interface().(Enum)
		if !ok {
			return fmt.Errorf("bitcode: value at index %d does not implement Enum", i)
		}
		discriminants[i] = enum.BitcodeVariant()
	}

	// Encode discriminants.
	encodeVariants(numVariants, discriminants, w)

	// Group values by variant and encode each variant's fields.
	for varIdx := range numVariants {
		var variantValues []reflect.Value
		for i, d := range discriminants {
			if int(d) == varIdx {
				variantValues = append(variantValues, values[i].Elem())
			}
		}
		if len(variantValues) > 0 {
			if err := encodeColumn(variantValues, w); err != nil {
				return fmt.Errorf("variant %d: %w", varIdx, err)
			}
		}
	}

	return nil
}
