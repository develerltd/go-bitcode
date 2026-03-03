package bitcode

import (
	"math"
	"reflect"
	"sync"
	"time"
	"unicode/utf8"
)

// fieldPlan holds pre-computed encode/decode closures for a single struct field.
type fieldPlan struct {
	encode func(sv reflect.Value, w *writer) error
	decode func(r *reader, sv reflect.Value) error
}

// structPlan holds a cached list of fieldPlans for a struct type.
type structPlan struct {
	fields []fieldPlan
}

var structPlanCache sync.Map

func getStructPlan(t reflect.Type) *structPlan {
	if v, ok := structPlanCache.Load(t); ok {
		return v.(*structPlan)
	}
	plan := buildStructPlan(t)
	structPlanCache.Store(t, plan)
	return plan
}

func buildStructPlan(t reflect.Type) *structPlan {
	fields := structFields(t)
	var plans []fieldPlan
	for _, fi := range fields {
		if fi.skip {
			continue
		}
		plans = append(plans, buildFieldPlan(t, fi))
	}
	return &structPlan{fields: plans}
}

// --- Single-value encode/decode helpers ---
// Each produces byte-identical output to calling the column encoder with count=1.

func encodeSingleU32(v uint32, w *writer) {
	bp := intPackingForMaxU32(v)
	writeIntPackingHeader(bp, intPacking32, false, w)
	switch bp {
	case intPacking32:
		w.WriteUint32LE(v)
	case intPacking16:
		w.WriteUint16LE(uint16(v))
	case intPacking8:
		w.WriteByte(byte(v))
	}
}

func encodeSingleI32(v int32, w *writer) {
	u := uint32(v)
	var bp intPacking
	if v >= 0 {
		bp = intPackingForMaxU32(u)
	} else {
		bp = intPacking32
	}
	writeIntPackingHeader(bp, intPacking32, false, w)
	switch bp {
	case intPacking32:
		w.WriteUint32LE(u)
	case intPacking16:
		w.WriteUint16LE(uint16(u))
	case intPacking8:
		w.WriteByte(byte(u))
	}
}

func decodeSingleU32(r *reader) (uint32, error) {
	p, hasOffset, err := readIntPackingHeader(r, intPacking32)
	if err != nil {
		return 0, err
	}
	var minVal uint32
	if hasOffset {
		minVal, err = r.ReadUint32LE()
		if err != nil {
			return 0, err
		}
	}
	var v uint32
	switch p {
	case intPacking32:
		v, err = r.ReadUint32LE()
	case intPacking16:
		var u uint16
		u, err = r.ReadUint16LE()
		v = uint32(u)
	case intPacking8:
		var b byte
		b, err = r.ReadByte()
		v = uint32(b)
	default:
		return 0, &InvalidPackingError{}
	}
	if err != nil {
		return 0, err
	}
	if hasOffset {
		v += minVal
	}
	return v, nil
}

func encodeSingleU64(v uint64, w *writer) {
	bp := intPackingForMaxU64(v)
	writeIntPackingHeader(bp, intPacking64, false, w)
	switch bp {
	case intPacking64:
		w.WriteUint64LE(v)
	case intPacking32:
		w.WriteUint32LE(uint32(v))
	case intPacking16:
		w.WriteUint16LE(uint16(v))
	case intPacking8:
		w.WriteByte(byte(v))
	}
}

func encodeSingleI64(v int64, w *writer) {
	u := uint64(v)
	var bp intPacking
	if v >= 0 {
		bp = intPackingForMaxU64(u)
	} else {
		bp = intPacking64
	}
	writeIntPackingHeader(bp, intPacking64, false, w)
	switch bp {
	case intPacking64:
		w.WriteUint64LE(u)
	case intPacking32:
		w.WriteUint32LE(uint32(u))
	case intPacking16:
		w.WriteUint16LE(uint16(u))
	case intPacking8:
		w.WriteByte(byte(u))
	}
}

func decodeSingleU64(r *reader) (uint64, error) {
	p, hasOffset, err := readIntPackingHeader(r, intPacking64)
	if err != nil {
		return 0, err
	}
	var minVal uint64
	if hasOffset {
		minVal, err = r.ReadUint64LE()
		if err != nil {
			return 0, err
		}
	}
	var v uint64
	switch p {
	case intPacking64:
		v, err = r.ReadUint64LE()
	case intPacking32:
		var u uint32
		u, err = r.ReadUint32LE()
		v = uint64(u)
	case intPacking16:
		var u uint16
		u, err = r.ReadUint16LE()
		v = uint64(u)
	case intPacking8:
		var b byte
		b, err = r.ReadByte()
		v = uint64(b)
	default:
		return 0, &InvalidPackingError{}
	}
	if err != nil {
		return 0, err
	}
	if hasOffset {
		v += minVal
	}
	return v, nil
}

func encodeSingleU128(v Uint128, w *writer) {
	bp := intPackingForMaxU128(v)
	writeIntPackingHeader(bp, intPacking128, false, w)
	switch bp {
	case intPacking128:
		w.WriteUint128LE(v)
	case intPacking64:
		w.WriteUint64LE(v.Lo)
	case intPacking32:
		w.WriteUint32LE(uint32(v.Lo))
	case intPacking16:
		w.WriteUint16LE(uint16(v.Lo))
	case intPacking8:
		w.WriteByte(byte(v.Lo))
	}
}

func decodeSingleU128(r *reader) (Uint128, error) {
	p, hasOffset, err := readIntPackingHeader(r, intPacking128)
	if err != nil {
		return Uint128{}, err
	}
	var minVal Uint128
	if hasOffset {
		minVal, err = r.ReadUint128LE()
		if err != nil {
			return Uint128{}, err
		}
	}
	var v Uint128
	switch p {
	case intPacking128:
		v, err = r.ReadUint128LE()
	case intPacking64:
		var u uint64
		u, err = r.ReadUint64LE()
		v = Uint128{Lo: u}
	case intPacking32:
		var u uint32
		u, err = r.ReadUint32LE()
		v = Uint128{Lo: uint64(u)}
	case intPacking16:
		var u uint16
		u, err = r.ReadUint16LE()
		v = Uint128{Lo: uint64(u)}
	case intPacking8:
		var b byte
		b, err = r.ReadByte()
		v = Uint128{Lo: uint64(b)}
	default:
		return Uint128{}, &InvalidPackingError{}
	}
	if err != nil {
		return Uint128{}, err
	}
	if hasOffset {
		v = uint128Add(v, minVal)
	}
	return v, nil
}

func encodeSingleF32(v float32, w *writer) {
	bits := math.Float32bits(v)
	w.buf = append(w.buf, byte(bits), byte(bits>>8), byte(bits>>16), byte(bits>>24))
}

func decodeSingleF32(r *reader) (float32, error) {
	data, err := r.ReadBytes(4)
	if err != nil {
		return 0, err
	}
	bits := uint32(data[0]) | uint32(data[1])<<8 | uint32(data[2])<<16 | uint32(data[3])<<24
	return math.Float32frombits(bits), nil
}

func encodeSingleF64(v float64, w *writer) {
	encodeSingleU64(math.Float64bits(v), w)
}

func decodeSingleF64(r *reader) (float64, error) {
	u, err := decodeSingleU64(r)
	if err != nil {
		return 0, err
	}
	return math.Float64frombits(u), nil
}

func encodeSingleString(s string, w *writer) {
	l := len(s)
	if l < 255 {
		w.WriteByte(byte(l))
	} else {
		w.WriteByte(255)
		encodeSingleU64(uint64(l), w)
	}
	w.WriteString(s)
}

func decodeSingleString(r *reader) (string, error) {
	b, err := r.ReadByte()
	if err != nil {
		return "", err
	}
	var length int
	if b < 255 {
		length = int(b)
	} else {
		l, err := decodeSingleU64(r)
		if err != nil {
			return "", err
		}
		length = int(l)
	}
	data, err := r.ReadBytes(length)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		return "", ErrInvalidUTF8
	}
	return string(data), nil
}

// --- Plan building ---

var (
	uint128Type = reflect.TypeOf(Uint128{})
	int128Type  = reflect.TypeOf(Int128{})
)

func buildFieldPlan(structType reflect.Type, fi fieldInfo) fieldPlan {
	idx := fi.index
	fieldType := structType.Field(idx).Type

	// Check special types first.
	switch fieldType {
	case durationType:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				d := time.Duration(sv.Field(idx).Int())
				s := uint64(d / time.Second)
				n := uint32(d % time.Second)
				if n > 999999999 {
					return ErrInvalidNanos
				}
				encodeSingleU64(s, w)
				encodeSingleU32(n, w)
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				s, err := decodeSingleU64(r)
				if err != nil {
					return err
				}
				n, err := decodeSingleU32(r)
				if err != nil {
					return err
				}
				if n > 999999999 {
					return ErrInvalidNanos
				}
				sv.Field(idx).SetInt(int64(time.Duration(s)*time.Second + time.Duration(n)))
				return nil
			},
		}

	case uint128Type:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				fv := sv.Field(idx)
				v := Uint128{Lo: fv.Field(0).Uint(), Hi: fv.Field(1).Uint()}
				encodeSingleU128(v, w)
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				v, err := decodeSingleU128(r)
				if err != nil {
					return err
				}
				fv := sv.Field(idx)
				fv.Field(0).SetUint(v.Lo)
				fv.Field(1).SetUint(v.Hi)
				return nil
			},
		}

	case int128Type:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				fv := sv.Field(idx)
				v := Uint128{Lo: fv.Field(0).Uint(), Hi: fv.Field(1).Uint()}
				encodeSingleU128(v, w)
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				v, err := decodeSingleU128(r)
				if err != nil {
					return err
				}
				fv := sv.Field(idx)
				fv.Field(0).SetUint(v.Lo)
				fv.Field(1).SetUint(v.Hi)
				return nil
			},
		}
	}

	switch fieldType.Kind() {
	case reflect.Bool:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				if sv.Field(idx).Bool() {
					w.WriteByte(1)
				} else {
					w.WriteByte(0)
				}
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				b, err := r.ReadByte()
				if err != nil {
					return err
				}
				sv.Field(idx).SetBool(b&1 != 0)
				return nil
			},
		}

	case reflect.Uint8:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				w.WriteByte(byte(sv.Field(idx).Uint()))
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				b, err := r.ReadByte()
				if err != nil {
					return err
				}
				sv.Field(idx).SetUint(uint64(b))
				return nil
			},
		}

	case reflect.Int8:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				w.WriteByte(byte(sv.Field(idx).Int()))
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				b, err := r.ReadByte()
				if err != nil {
					return err
				}
				sv.Field(idx).SetInt(int64(int8(b)))
				return nil
			},
		}

	case reflect.Uint16:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				w.WriteUint16LE(uint16(sv.Field(idx).Uint()))
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				v, err := r.ReadUint16LE()
				if err != nil {
					return err
				}
				sv.Field(idx).SetUint(uint64(v))
				return nil
			},
		}

	case reflect.Int16:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				w.WriteUint16LE(uint16(sv.Field(idx).Int()))
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				v, err := r.ReadUint16LE()
				if err != nil {
					return err
				}
				sv.Field(idx).SetInt(int64(int16(v)))
				return nil
			},
		}

	case reflect.Uint32:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				encodeSingleU32(uint32(sv.Field(idx).Uint()), w)
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				v, err := decodeSingleU32(r)
				if err != nil {
					return err
				}
				sv.Field(idx).SetUint(uint64(v))
				return nil
			},
		}

	case reflect.Int32:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				encodeSingleI32(int32(sv.Field(idx).Int()), w)
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				v, err := decodeSingleU32(r)
				if err != nil {
					return err
				}
				sv.Field(idx).SetInt(int64(int32(v)))
				return nil
			},
		}

	case reflect.Uint64, reflect.Uint:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				encodeSingleU64(sv.Field(idx).Uint(), w)
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				v, err := decodeSingleU64(r)
				if err != nil {
					return err
				}
				sv.Field(idx).SetUint(v)
				return nil
			},
		}

	case reflect.Int64, reflect.Int:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				encodeSingleI64(sv.Field(idx).Int(), w)
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				v, err := decodeSingleU64(r)
				if err != nil {
					return err
				}
				sv.Field(idx).SetInt(int64(v))
				return nil
			},
		}

	case reflect.Float32:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				encodeSingleF32(float32(sv.Field(idx).Float()), w)
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				v, err := decodeSingleF32(r)
				if err != nil {
					return err
				}
				sv.Field(idx).SetFloat(float64(v))
				return nil
			},
		}

	case reflect.Float64:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				encodeSingleF64(sv.Field(idx).Float(), w)
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				v, err := decodeSingleF64(r)
				if err != nil {
					return err
				}
				sv.Field(idx).SetFloat(v)
				return nil
			},
		}

	case reflect.String:
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				encodeSingleString(sv.Field(idx).String(), w)
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				s, err := decodeSingleString(r)
				if err != nil {
					return err
				}
				sv.Field(idx).SetString(s)
				return nil
			},
		}

	case reflect.Struct:
		innerPlan := getStructPlan(fieldType)
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				fv := sv.Field(idx)
				for _, fp := range innerPlan.fields {
					if err := fp.encode(fv, w); err != nil {
						return err
					}
				}
				return nil
			},
			decode: func(r *reader, sv reflect.Value) error {
				fv := sv.Field(idx)
				for _, fp := range innerPlan.fields {
					if err := fp.decode(r, fv); err != nil {
						return err
					}
				}
				return nil
			},
		}

	default:
		// Fallback for Ptr, Slice, Array, Map, Interface.
		return fieldPlan{
			encode: func(sv reflect.Value, w *writer) error {
				return encodeColumn([]reflect.Value{sv.Field(idx)}, w)
			},
			decode: func(r *reader, sv reflect.Value) error {
				vals, err := decodeColumn(r, 1, fieldType)
				if err != nil {
					return err
				}
				if len(vals) > 0 {
					sv.Field(idx).Set(vals[0])
				}
				return nil
			},
		}
	}
}
