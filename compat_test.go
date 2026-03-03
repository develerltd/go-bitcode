package bitcode

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// readTestVector reads a binary test vector file.
func readTestVector(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("testdata", name+".bin")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read test vector %s: %v", name, err)
	}
	return data
}

// compatEncode encodes v and compares with the Rust test vector.
func compatEncode[T any](t *testing.T, name string, v T) {
	t.Helper()
	data, err := Encode(v)
	if err != nil {
		t.Fatalf("%s: Encode error: %v", name, err)
	}
	expected := readTestVector(t, name)
	if !bytes.Equal(data, expected) {
		t.Errorf("%s: Go encode = %v, Rust = %v", name, data, expected)
	}
}

// compatDecode decodes a Rust test vector and verifies the value.
func compatDecode[T comparable](t *testing.T, name string, expected T) {
	t.Helper()
	data := readTestVector(t, name)
	var got T
	if err := Decode(data, &got); err != nil {
		t.Fatalf("%s: Decode error: %v", name, err)
	}
	if got != expected {
		t.Errorf("%s: decoded %v, want %v", name, got, expected)
	}
}

// compatRoundTrip encodes v, compares with Rust vector, then decodes and compares.
func compatRoundTrip[T comparable](t *testing.T, name string, v T) {
	t.Helper()
	compatEncode(t, name, v)
	compatDecode(t, name, v)
}

func TestCompatBool(t *testing.T) {
	compatRoundTrip(t, "bool_true", true)
	compatRoundTrip(t, "bool_false", false)
}

func TestCompatU8(t *testing.T) {
	compatRoundTrip(t, "u8_0", uint8(0))
	compatRoundTrip(t, "u8_255", uint8(255))
}

func TestCompatI8(t *testing.T) {
	compatRoundTrip(t, "i8_0", int8(0))
	compatRoundTrip(t, "i8_neg1", int8(-1))
	compatRoundTrip(t, "i8_127", int8(127))
	compatRoundTrip(t, "i8_neg128", int8(-128))
}

func TestCompatU16(t *testing.T) {
	compatRoundTrip(t, "u16_0", uint16(0))
	compatRoundTrip(t, "u16_1234", uint16(1234))
	compatRoundTrip(t, "u16_max", uint16(0xFFFF))
}

func TestCompatI16(t *testing.T) {
	compatRoundTrip(t, "i16_neg1", int16(-1))
}

func TestCompatU32(t *testing.T) {
	compatRoundTrip(t, "u32_0", uint32(0))
	compatRoundTrip(t, "u32_42", uint32(42))
	compatRoundTrip(t, "u32_max", uint32(0xFFFFFFFF))
}

func TestCompatI32(t *testing.T) {
	compatRoundTrip(t, "i32_neg1", int32(-1))
}

func TestCompatU64(t *testing.T) {
	compatRoundTrip(t, "u64_0", uint64(0))
	compatRoundTrip(t, "u64_42", uint64(42))
	compatRoundTrip(t, "u64_max", uint64(0xFFFFFFFFFFFFFFFF))
}

func TestCompatI64(t *testing.T) {
	compatRoundTrip(t, "i64_neg1", int64(-1))
}

func TestCompatF32(t *testing.T) {
	compatRoundTrip(t, "f32_0", float32(0.0))
	compatRoundTrip(t, "f32_1_5", float32(1.5))
	compatRoundTrip(t, "f32_neg1_5", float32(-1.5))
}

func TestCompatF64(t *testing.T) {
	compatRoundTrip(t, "f64_0", float64(0.0))
	compatRoundTrip(t, "f64_1_5", float64(1.5))
}

func TestCompatString(t *testing.T) {
	compatRoundTrip(t, "string_empty", "")
	compatRoundTrip(t, "string_hello", "hello")
	compatRoundTrip(t, "string_unicode", "日本語")
}

func TestCompatOption(t *testing.T) {
	// None
	compatEncode(t, "option_none", (*uint32)(nil))
	// Some(42)
	v := uint32(42)
	compatEncode(t, "option_some_42", &v)
}

type CompatSimpleStruct struct {
	X uint32
	Y uint32
}

func TestCompatSimpleStruct(t *testing.T) {
	compatEncode(t, "simple_struct", CompatSimpleStruct{X: 10, Y: 20})

	// Decode
	data := readTestVector(t, "simple_struct")
	var got CompatSimpleStruct
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.X != 10 || got.Y != 20 {
		t.Errorf("simple_struct: got %+v, want {X:10 Y:20}", got)
	}
}

type CompatNestedStruct struct {
	Name   string
	Values []uint32
	Inner  CompatSimpleStruct
}

func TestCompatNestedStruct(t *testing.T) {
	v := CompatNestedStruct{
		Name:   "test",
		Values: []uint32{1, 2, 3},
		Inner:  CompatSimpleStruct{X: 42, Y: 99},
	}
	compatEncode(t, "nested_struct", v)

	data := readTestVector(t, "nested_struct")
	var got CompatNestedStruct
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "test" || len(got.Values) != 3 || got.Inner.X != 42 {
		t.Errorf("nested_struct: got %+v", got)
	}
}

type CompatAllPrimitives struct {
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

func TestCompatAllPrimitives(t *testing.T) {
	v := CompatAllPrimitives{
		B:      true,
		U8Val:  42,
		I8Val:  -1,
		U16Val: 1000,
		I16Val: -500,
		U32Val: 100000,
		I32Val: -100000,
		U64Val: 1000000000000,
		I64Val: -1000000000000,
		F32Val: 3.14,
		F64Val: 2.71828,
	}
	compatEncode(t, "all_primitives", v)

	data := readTestVector(t, "all_primitives")
	var got CompatAllPrimitives
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}
	if got != v {
		t.Errorf("all_primitives: got %+v, want %+v", got, v)
	}
}

func TestCompatVecU32(t *testing.T) {
	// Empty vec
	compatEncode(t, "vec_empty", []uint32{})

	// [1, 2, 3]
	compatEncode(t, "vec_u32_123", []uint32{1, 2, 3})

	data := readTestVector(t, "vec_u32_123")
	var got []uint32
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}
	expected := []uint32{1, 2, 3}
	if len(got) != len(expected) {
		t.Fatalf("vec_u32_123: length %d, want %d", len(got), len(expected))
	}
	for i := range expected {
		if got[i] != expected[i] {
			t.Errorf("vec_u32_123[%d]: got %d, want %d", i, got[i], expected[i])
		}
	}
}

func TestCompatVecString(t *testing.T) {
	compatEncode(t, "vec_string", []string{"hello", "world"})
}

func TestCompatArrayU32(t *testing.T) {
	compatEncode(t, "array_u32_3", [3]uint32{1, 2, 3})

	data := readTestVector(t, "array_u32_3")
	var got [3]uint32
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}
	if got != [3]uint32{1, 2, 3} {
		t.Errorf("array_u32_3: got %v, want [1 2 3]", got)
	}
}

func TestCompatMap(t *testing.T) {
	m := map[string]int32{"a": 1, "b": 2}
	compatEncode(t, "map_string_i32", m)

	data := readTestVector(t, "map_string_i32")
	var got map[string]int32
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["a"] != 1 || got["b"] != 2 {
		t.Errorf("map_string_i32: got %v", got)
	}
}

func TestCompatVecStructs(t *testing.T) {
	v := []CompatSimpleStruct{
		{X: 1, Y: 10},
		{X: 2, Y: 20},
		{X: 3, Y: 30},
	}
	compatEncode(t, "vec_structs", v)
}

func TestCompatVecU8(t *testing.T) {
	compatEncode(t, "vec_u8", []byte{1, 2, 3, 4, 5})
}

// TestCompatWithOption tests struct with Option field.
type CompatWithOption struct {
	Value *uint32
}

func TestCompatWithOption(t *testing.T) {
	// None
	compatEncode(t, "with_option_none", CompatWithOption{Value: nil})
	// Some
	v := uint32(42)
	compatEncode(t, "with_option_some", CompatWithOption{Value: &v})
}

// Print a summary of all compat tests.
func TestCompatSummary(t *testing.T) {
	entries, err := os.ReadDir("testdata")
	if err != nil {
		t.Skip("testdata directory not found")
	}
	binCount := 0
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".bin" {
			binCount++
		}
	}
	fmt.Printf("Found %d test vector files in testdata/\n", binCount)
}
