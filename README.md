# go-bitcode

A Go library for binary serialization compatible with the Rust [bitcode](https://github.com/SoftbearStudios/bitcode) v0.6.x format.

Uses reflection and struct tags (similar to `encoding/json`) to encode and decode Go values into the bitcode binary format, enabling seamless interop between Go and Rust services.

## Installation

```
go get github.com/develerltd/go-bitcode
```

## Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/develerltd/go-bitcode"
)

type Message struct {
	ID   uint32
	Text string
	Tags []string
}

func main() {
	msg := Message{ID: 42, Text: "hello", Tags: []string{"a", "b"}}

	data, err := bitcode.Encode(msg)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("encoded %d bytes\n", len(data))

	var decoded Message
	if err := bitcode.Decode(data, &decoded); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("decoded: %+v\n", decoded)
}
```

## Type Mapping

| Go | Rust | Encoding |
|---|---|---|
| `bool` | `bool` | bit-packed |
| `uint8` / `byte` | `u8` | byte-packed |
| `int8` | `i8` | byte-packed |
| `uint16`, `int16` | `u16`, `i16` | int-packed |
| `uint32`, `int32` | `u32`, `i32` | int-packed |
| `uint64` / `uint`, `int64` / `int` | `u64`, `i64` | int-packed |
| `float32` | `f32` | mantissa/sign-exp split |
| `float64` | `f64` | as u64 |
| `string` | `String` | length + UTF-8 |
| `*T` | `Option<T>` | nil = None |
| `[]T` | `Vec<T>` | length + columnar |
| `[N]T` | `[T; N]` | fixed, no length prefix |
| `map[K]V` | `BTreeMap<K,V>` | keys sorted |
| `struct` | `struct` | fields in order |
| `Uint128` / `Int128` | `u128` / `i128` | int-packed |
| `time.Duration` | `Duration` | u64 secs + u32 nanos |

## Struct Tags

- `bitcode:"-"` — ignore the field
- `bitcode:"skip"` — skip encoding (zero value on decode)

## Enums

Rust enums are represented using an interface pattern:

```go
type Enum interface {
	BitcodeVariant() uint8
}

// Define variant types
type Circle struct{ Radius float32 }
func (Circle) BitcodeVariant() uint8 { return 0 }

type Rect struct{ W, H float32 }
func (Rect) BitcodeVariant() uint8 { return 1 }

// Register variants in Rust enum order
func init() {
	bitcode.RegisterEnum[Shape](Circle{}, Rect{})
}
```

Enum fields must be declared as interface types in structs.

## Compatibility

Binary output is byte-for-byte compatible with Rust bitcode v0.6.x. The test suite includes 24 cross-language compatibility tests validated against Rust-generated test vectors.

## License

Apache License 2.0 — see [LICENSE](LICENSE) for details.
