package bitcode

import (
	"errors"
	"fmt"
)

var (
	// ErrEOF is returned when the reader runs out of data.
	ErrEOF = errors.New("bitcode: unexpected end of input")

	// ErrInvalidBool is returned when a bool value is not 0 or 1.
	ErrInvalidBool = errors.New("bitcode: invalid bool value")

	// ErrInvalidUTF8 is returned when a string contains invalid UTF-8.
	ErrInvalidUTF8 = errors.New("bitcode: invalid UTF-8 string")

	// ErrInvalidNanos is returned when duration nanoseconds exceed 999999999.
	ErrInvalidNanos = errors.New("bitcode: nanoseconds exceed 999999999")

	// ErrNotPointer is returned when Decode receives a non-pointer value.
	ErrNotPointer = errors.New("bitcode: Decode requires a pointer argument")

	// ErrNilPointer is returned when Decode receives a nil pointer.
	ErrNilPointer = errors.New("bitcode: Decode requires a non-nil pointer")

	// ErrTrailingBytes is returned when data remains after decoding.
	ErrTrailingBytes = errors.New("bitcode: trailing bytes after decoding")
)

// UnsupportedTypeError is returned when encoding/decoding an unsupported type.
type UnsupportedTypeError struct {
	Type string
}

func (e *UnsupportedTypeError) Error() string {
	return fmt.Sprintf("bitcode: unsupported type: %s", e.Type)
}

// InvalidVariantError is returned when an enum variant index is out of range.
type InvalidVariantError struct {
	Index    uint8
	MaxCount int
}

func (e *InvalidVariantError) Error() string {
	return fmt.Sprintf("bitcode: invalid variant index %d (max %d)", e.Index, e.MaxCount)
}
