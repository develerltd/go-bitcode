package bitcode

import (
	"testing"
	"time"
)

// --- Primitive benchmarks ---

func BenchmarkEncodeBool(b *testing.B) {
	for b.Loop() {
		Encode(true)
	}
}

func BenchmarkDecodeBool(b *testing.B) {
	data, _ := Encode(true)
	var v bool
	for b.Loop() {
		Decode(data, &v)
	}
}

func BenchmarkEncodeUint32(b *testing.B) {
	for b.Loop() {
		Encode(uint32(42))
	}
}

func BenchmarkDecodeUint32(b *testing.B) {
	data, _ := Encode(uint32(42))
	var v uint32
	for b.Loop() {
		Decode(data, &v)
	}
}

func BenchmarkEncodeUint64(b *testing.B) {
	for b.Loop() {
		Encode(uint64(1234567890))
	}
}

func BenchmarkDecodeUint64(b *testing.B) {
	data, _ := Encode(uint64(1234567890))
	var v uint64
	for b.Loop() {
		Decode(data, &v)
	}
}

func BenchmarkEncodeFloat64(b *testing.B) {
	for b.Loop() {
		Encode(float64(3.14159))
	}
}

func BenchmarkDecodeFloat64(b *testing.B) {
	data, _ := Encode(float64(3.14159))
	var v float64
	for b.Loop() {
		Decode(data, &v)
	}
}

// --- String benchmarks ---

func BenchmarkEncodeStringShort(b *testing.B) {
	for b.Loop() {
		Encode("hello")
	}
}

func BenchmarkDecodeStringShort(b *testing.B) {
	data, _ := Encode("hello")
	var v string
	for b.Loop() {
		Decode(data, &v)
	}
}

func BenchmarkEncodeString1K(b *testing.B) {
	s := make([]byte, 1024)
	for i := range s {
		s[i] = byte('a' + i%26)
	}
	str := string(s)
	for b.Loop() {
		Encode(str)
	}
}

func BenchmarkDecodeString1K(b *testing.B) {
	s := make([]byte, 1024)
	for i := range s {
		s[i] = byte('a' + i%26)
	}
	data, _ := Encode(string(s))
	var v string
	for b.Loop() {
		Decode(data, &v)
	}
}

// --- Slice benchmarks ---

func benchSliceU32(b *testing.B, n int) {
	vals := make([]uint32, n)
	for i := range vals {
		vals[i] = uint32(i)
	}
	b.Run("Encode", func(b *testing.B) {
		for b.Loop() {
			Encode(vals)
		}
	})
	data, _ := Encode(vals)
	b.Run("Decode", func(b *testing.B) {
		var got []uint32
		for b.Loop() {
			Decode(data, &got)
		}
	})
}

func BenchmarkSliceU32_10(b *testing.B)   { benchSliceU32(b, 10) }
func BenchmarkSliceU32_100(b *testing.B)  { benchSliceU32(b, 100) }
func BenchmarkSliceU32_1000(b *testing.B) { benchSliceU32(b, 1000) }

func benchSliceBytes(b *testing.B, n int) {
	vals := make([]byte, n)
	for i := range vals {
		vals[i] = byte(i)
	}
	b.Run("Encode", func(b *testing.B) {
		for b.Loop() {
			Encode(vals)
		}
	})
	data, _ := Encode(vals)
	b.Run("Decode", func(b *testing.B) {
		var got []byte
		for b.Loop() {
			Decode(data, &got)
		}
	})
}

func BenchmarkSliceBytes_100(b *testing.B)  { benchSliceBytes(b, 100) }
func BenchmarkSliceBytes_1000(b *testing.B) { benchSliceBytes(b, 1000) }

// --- Struct benchmarks ---

type BenchSimple struct {
	X uint32
	Y uint32
}

func BenchmarkEncodeSimpleStruct(b *testing.B) {
	v := BenchSimple{X: 10, Y: 20}
	for b.Loop() {
		Encode(v)
	}
}

func BenchmarkDecodeSimpleStruct(b *testing.B) {
	data, _ := Encode(BenchSimple{X: 10, Y: 20})
	var v BenchSimple
	for b.Loop() {
		Decode(data, &v)
	}
}

type BenchNested struct {
	Name   string
	Values []uint32
	Inner  BenchSimple
}

func BenchmarkEncodeNestedStruct(b *testing.B) {
	v := BenchNested{
		Name:   "test",
		Values: []uint32{1, 2, 3, 4, 5},
		Inner:  BenchSimple{X: 42, Y: 99},
	}
	for b.Loop() {
		Encode(v)
	}
}

func BenchmarkDecodeNestedStruct(b *testing.B) {
	v := BenchNested{
		Name:   "test",
		Values: []uint32{1, 2, 3, 4, 5},
		Inner:  BenchSimple{X: 42, Y: 99},
	}
	data, _ := Encode(v)
	var got BenchNested
	for b.Loop() {
		Decode(data, &got)
	}
}

type BenchAllPrimitives struct {
	B      bool
	U8Val  uint8
	I8Val  int8
	U16Val uint16
	I16Val int16
	U32Val uint32
	I32Val int32
	U64Val uint64
	I64Val int64
	F32Val float32
	F64Val float64
}

func BenchmarkEncodeAllPrimitives(b *testing.B) {
	v := BenchAllPrimitives{
		B: true, U8Val: 42, I8Val: -1,
		U16Val: 1000, I16Val: -500,
		U32Val: 100000, I32Val: -100000,
		U64Val: 1000000000000, I64Val: -1000000000000,
		F32Val: 3.14, F64Val: 2.71828,
	}
	for b.Loop() {
		Encode(v)
	}
}

func BenchmarkDecodeAllPrimitives(b *testing.B) {
	v := BenchAllPrimitives{
		B: true, U8Val: 42, I8Val: -1,
		U16Val: 1000, I16Val: -500,
		U32Val: 100000, I32Val: -100000,
		U64Val: 1000000000000, I64Val: -1000000000000,
		F32Val: 3.14, F64Val: 2.71828,
	}
	data, _ := Encode(v)
	var got BenchAllPrimitives
	for b.Loop() {
		Decode(data, &got)
	}
}

// --- Vec of structs (columnar encoding) ---

func benchVecStructs(b *testing.B, n int) {
	vals := make([]BenchSimple, n)
	for i := range vals {
		vals[i] = BenchSimple{X: uint32(i), Y: uint32(i * 10)}
	}
	b.Run("Encode", func(b *testing.B) {
		for b.Loop() {
			Encode(vals)
		}
	})
	data, _ := Encode(vals)
	b.Run("Decode", func(b *testing.B) {
		var got []BenchSimple
		for b.Loop() {
			Decode(data, &got)
		}
	})
}

func BenchmarkVecStructs_10(b *testing.B)   { benchVecStructs(b, 10) }
func BenchmarkVecStructs_100(b *testing.B)  { benchVecStructs(b, 100) }
func BenchmarkVecStructs_1000(b *testing.B) { benchVecStructs(b, 1000) }

// --- Map benchmarks ---

func benchMap(b *testing.B, n int) {
	m := make(map[string]int32, n)
	for i := 0; i < n; i++ {
		m[string(rune('a'+i%26))+string(rune('0'+i/26))] = int32(i)
	}
	b.Run("Encode", func(b *testing.B) {
		for b.Loop() {
			Encode(m)
		}
	})
	data, _ := Encode(m)
	b.Run("Decode", func(b *testing.B) {
		var got map[string]int32
		for b.Loop() {
			Decode(data, &got)
		}
	})
}

func BenchmarkMap_10(b *testing.B)  { benchMap(b, 10) }
func BenchmarkMap_100(b *testing.B) { benchMap(b, 100) }

// --- Duration ---

func BenchmarkEncodeDuration(b *testing.B) {
	d := 5*time.Second + 500*time.Millisecond
	for b.Loop() {
		Encode(d)
	}
}

func BenchmarkDecodeDuration(b *testing.B) {
	d := 5*time.Second + 500*time.Millisecond
	data, _ := Encode(d)
	var got time.Duration
	for b.Loop() {
		Decode(data, &got)
	}
}
