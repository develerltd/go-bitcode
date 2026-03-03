package bitcode

// Uint128 represents a 128-bit unsigned integer, matching Rust's u128.
type Uint128 struct {
	Lo uint64
	Hi uint64
}

// Int128 represents a 128-bit signed integer, matching Rust's i128.
// Stored as two's complement in Lo/Hi.
type Int128 struct {
	Lo uint64
	Hi uint64
}

// Enum is the interface that tagged union types must implement.
// The BitcodeVariant method returns the variant index (0-based).
type Enum interface {
	BitcodeVariant() uint8
}
