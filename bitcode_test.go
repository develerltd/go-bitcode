package bitcode

import (
	"math"
	"reflect"
	"testing"
	"time"
)

// roundTrip encodes v, then decodes into a new value of the same type and compares.
func roundTrip[T any](t *testing.T, v T) {
	t.Helper()
	data, err := Encode(v)
	if err != nil {
		t.Fatalf("Encode(%v) error: %v", v, err)
	}
	var got T
	if err := Decode(data, &got); err != nil {
		t.Fatalf("Decode error: %v (data=%v)", err, data)
	}
	if !reflect.DeepEqual(v, got) {
		t.Errorf("round-trip mismatch: got %v, want %v", got, v)
	}
}

func TestBool(t *testing.T) {
	roundTrip(t, true)
	roundTrip(t, false)
}

func TestIntegers(t *testing.T) {
	roundTrip(t, uint8(0))
	roundTrip(t, uint8(255))
	roundTrip(t, int8(0))
	roundTrip(t, int8(-1))
	roundTrip(t, int8(127))
	roundTrip(t, int8(-128))
	roundTrip(t, uint16(0))
	roundTrip(t, uint16(0xFFFF))
	roundTrip(t, int16(-1))
	roundTrip(t, uint32(0))
	roundTrip(t, uint32(0xFFFFFFFF))
	roundTrip(t, int32(-1))
	roundTrip(t, uint64(0))
	roundTrip(t, uint64(0xFFFFFFFFFFFFFFFF))
	roundTrip(t, int64(-1))
	roundTrip(t, int(42))
	roundTrip(t, uint(42))
}

func TestFloats(t *testing.T) {
	roundTrip(t, float32(0))
	roundTrip(t, float32(1.5))
	roundTrip(t, float32(-1.5))
	roundTrip(t, float32(math.MaxFloat32))
	roundTrip(t, float64(0))
	roundTrip(t, float64(1.5))
	roundTrip(t, float64(math.MaxFloat64))

	// NaN: special case — NaN != NaN, so check bits.
	data, err := Encode(float32(math.NaN()))
	if err != nil {
		t.Fatal(err)
	}
	var got float32
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}
	if !math.IsNaN(float64(got)) {
		t.Errorf("NaN round-trip: got %v", got)
	}
}

func TestString(t *testing.T) {
	roundTrip(t, "")
	roundTrip(t, "hello")
	roundTrip(t, "hello world")
	roundTrip(t, "日本語")
	roundTrip(t, "🎉")
}

func TestUint128(t *testing.T) {
	roundTrip(t, Uint128{Lo: 0, Hi: 0})
	roundTrip(t, Uint128{Lo: 42, Hi: 0})
	roundTrip(t, Uint128{Lo: 0xFFFFFFFFFFFFFFFF, Hi: 0xFFFFFFFFFFFFFFFF})
}

func TestInt128(t *testing.T) {
	roundTrip(t, Int128{Lo: 0, Hi: 0})
	roundTrip(t, Int128{Lo: 0xFFFFFFFFFFFFFFFF, Hi: 0xFFFFFFFFFFFFFFFF}) // -1
}

func TestPointerOption(t *testing.T) {
	// nil pointer = None
	var p *int
	roundTrip(t, p)

	// non-nil pointer = Some
	v := 42
	roundTrip(t, &v)
}

func TestSlice(t *testing.T) {
	roundTrip(t, []uint32{1, 2, 3})
	roundTrip(t, []string{"hello", "world"})

	// nil and empty slices both encode as empty Vec; decode always produces empty (not nil).
	for _, input := range [][]uint32{nil, {}} {
		data, err := Encode(input)
		if err != nil {
			t.Fatal(err)
		}
		var got []uint32
		if err := Decode(data, &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Errorf("expected empty slice, got %v", got)
		}
	}
}

func TestByteSlice(t *testing.T) {
	roundTrip(t, []byte{1, 2, 3, 4, 5})

	for _, input := range [][]byte{nil, {}} {
		data, err := Encode(input)
		if err != nil {
			t.Fatal(err)
		}
		var got []byte
		if err := Decode(data, &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Errorf("expected empty byte slice, got %v", got)
		}
	}
}

func TestArray(t *testing.T) {
	roundTrip(t, [3]uint32{1, 2, 3})
	roundTrip(t, [0]uint32{})
	roundTrip(t, [2]string{"a", "b"})
}

func TestMap(t *testing.T) {
	roundTrip(t, map[string]int32{"a": 1, "b": 2})
	roundTrip(t, map[uint32]string{1: "one", 2: "two"})

	// nil map encodes as empty; decode produces empty map (not nil).
	data, err := Encode(map[string]int32(nil))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]int32
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty map, got %v", got)
	}
}

type SimpleStruct struct {
	X uint32
	Y uint32
}

func TestStruct(t *testing.T) {
	roundTrip(t, SimpleStruct{X: 10, Y: 20})
}

type NestedStruct struct {
	Name   string
	Values []uint32
	Inner  SimpleStruct
}

func TestNestedStruct(t *testing.T) {
	roundTrip(t, NestedStruct{
		Name:   "test",
		Values: []uint32{1, 2, 3},
		Inner:  SimpleStruct{X: 42, Y: 99},
	})
}

type TaggedStruct struct {
	Keep    uint32
	Skip    uint32 `bitcode:"skip"`
	Ignored uint32 `bitcode:"-"`
}

func TestStructTags(t *testing.T) {
	original := TaggedStruct{Keep: 42, Skip: 99, Ignored: 100}
	data, err := Encode(original)
	if err != nil {
		t.Fatal(err)
	}
	var got TaggedStruct
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Keep != 42 {
		t.Errorf("Keep = %d, want 42", got.Keep)
	}
	if got.Skip != 0 {
		t.Errorf("Skip = %d, want 0 (should be zero on decode)", got.Skip)
	}
	if got.Ignored != 0 {
		t.Errorf("Ignored = %d, want 0 (should be ignored)", got.Ignored)
	}
}

func TestDuration(t *testing.T) {
	roundTrip(t, time.Duration(0))
	roundTrip(t, time.Second)
	roundTrip(t, 5*time.Second+500*time.Millisecond)
}

func TestDecodeErrors(t *testing.T) {
	// Non-pointer.
	if err := Decode(nil, 42); err != ErrNotPointer {
		t.Errorf("expected ErrNotPointer, got %v", err)
	}

	// Nil pointer.
	var p *int
	if err := Decode(nil, p); err != ErrNilPointer {
		t.Errorf("expected ErrNilPointer, got %v", err)
	}

	// Trailing bytes.
	data, _ := Encode(uint8(42))
	data = append(data, 0xFF) // extra byte
	var v uint8
	if err := Decode(data, &v); err != ErrTrailingBytes {
		t.Errorf("expected ErrTrailingBytes, got %v", err)
	}
}

// Test that encoding a struct with a slice of structs works (columnar encoding).
type Inner struct {
	A uint16
	B uint16
}

type Outer struct {
	Items []Inner
}

func TestColumnarEncoding(t *testing.T) {
	v := Outer{
		Items: []Inner{
			{A: 1, B: 10},
			{A: 2, B: 20},
			{A: 3, B: 30},
		},
	}
	roundTrip(t, v)
}

// Test map with sorted keys — encoding must sort keys.
func TestMapSortedKeys(t *testing.T) {
	m := map[uint32]string{
		3: "three",
		1: "one",
		2: "two",
	}
	data, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	var got map[uint32]string
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m, got) {
		t.Errorf("map round-trip mismatch: got %v, want %v", got, m)
	}
}

func TestOptionWithStruct(t *testing.T) {
	v := &SimpleStruct{X: 42, Y: 99}
	roundTrip(t, v)
}

// Enum test types.
type MyEnum interface {
	Enum
}

type VariantA struct {
	Value uint32
}

func (VariantA) BitcodeVariant() uint8 { return 0 }

type VariantB struct {
	Name string
}

func (VariantB) BitcodeVariant() uint8 { return 1 }

func init() {
	RegisterEnum[MyEnum](VariantA{}, VariantB{})
}

type EnumContainer struct {
	Shape MyEnum
}

func TestEnum(t *testing.T) {
	// Enums work as struct fields where the interface type is preserved by reflect.
	c := EnumContainer{Shape: VariantA{Value: 42}}
	data, err := Encode(c)
	if err != nil {
		t.Fatal(err)
	}

	var got EnumContainer
	if err := Decode(data, &got); err != nil {
		t.Fatal(err)
	}

	gotA, ok := got.Shape.(VariantA)
	if !ok {
		t.Fatalf("expected VariantA, got %T", got.Shape)
	}
	if gotA.Value != 42 {
		t.Errorf("VariantA.Value = %d, want 42", gotA.Value)
	}
}

// TestPlanVsColumnPath verifies that the plan-based fast path produces
// byte-identical output to the column-based path for every struct type.
func TestPlanVsColumnPath(t *testing.T) {
	type AllPrimitives struct {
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
		Str    string
	}

	type WithNested struct {
		Name  string
		Inner SimpleStruct
	}

	type WithSlice struct {
		Items []uint32
	}

	type WithOption struct {
		Val *uint32
	}

	type WithDuration struct {
		D time.Duration
	}

	type WithU128 struct {
		V Uint128
	}

	type WithI128 struct {
		V Int128
	}

	type WithMap struct {
		M map[string]int32
	}

	tests := []struct {
		name string
		val  any
	}{
		{"SimpleStruct", SimpleStruct{X: 10, Y: 20}},
		{"AllPrimitives", AllPrimitives{
			B: true, U8Val: 42, I8Val: -1,
			U16Val: 1000, I16Val: -500,
			U32Val: 100000, I32Val: -100000,
			U64Val: 1000000000000, I64Val: -1000000000000,
			F32Val: 3.14, F64Val: 2.71828,
			Str: "hello",
		}},
		{"AllPrimitivesZero", AllPrimitives{}},
		{"WithNested", WithNested{Name: "test", Inner: SimpleStruct{X: 42, Y: 99}}},
		{"WithSlice", WithSlice{Items: []uint32{1, 2, 3}}},
		{"WithSliceEmpty", WithSlice{Items: nil}},
		{"WithOptionSome", func() any { v := uint32(42); return WithOption{Val: &v} }()},
		{"WithOptionNone", WithOption{Val: nil}},
		{"WithDuration", WithDuration{D: 5*time.Second + 500*time.Millisecond}},
		{"WithU128", WithU128{V: Uint128{Lo: 42, Hi: 100}}},
		{"WithI128", WithI128{V: Int128{Lo: 0xFFFFFFFFFFFFFFFF, Hi: 0xFFFFFFFFFFFFFFFF}}},
		{"WithMap", WithMap{M: map[string]int32{"a": 1, "b": 2}}},
		{"EnumContainer", EnumContainer{Shape: VariantA{Value: 42}}},
		{"TaggedStruct", TaggedStruct{Keep: 42, Skip: 99, Ignored: 100}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Plan path (current Encode).
			planData, err := Encode(tt.val)
			if err != nil {
				t.Fatalf("plan Encode error: %v", err)
			}

			// Column path via encodeColumn.
			rv := reflect.ValueOf(tt.val)
			var w writer
			if err := encodeColumn([]reflect.Value{rv}, &w); err != nil {
				t.Fatalf("column Encode error: %v", err)
			}
			colData := w.Bytes()

			if !reflect.DeepEqual(planData, colData) {
				t.Errorf("plan vs column mismatch:\n  plan=%v\n  col =%v", planData, colData)
			}

			// Also verify decode round-trip.
			decoded := reflect.New(rv.Type()).Interface()
			if err := Decode(planData, decoded); err != nil {
				t.Fatalf("Decode error: %v", err)
			}
			got := reflect.ValueOf(decoded).Elem().Interface()
			// Skip decode comparison for cases with known nil vs empty slice/map differences.
			switch tt.name {
			case "TaggedStruct":
				want := TaggedStruct{Keep: 42, Skip: 0, Ignored: 0}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("decode mismatch: got %v, want %v", got, want)
				}
			case "WithSliceEmpty":
				// nil encodes as empty Vec; decode produces empty (not nil).
			default:
				if !reflect.DeepEqual(tt.val, got) {
					t.Errorf("decode mismatch: got %v, want %v", got, tt.val)
				}
			}
		})
	}
}
