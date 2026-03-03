package bitcode

import (
	"fmt"
	"reflect"
	"sync"
)

// enumRegistry stores the variant types for a registered enum interface.
type enumRegistry struct {
	variants []reflect.Type // variant types in registration order (matches Rust enum order)
}

var (
	enumRegistryMap sync.Map // map[reflect.Type]*enumRegistry
)

// RegisterEnum registers the variant types for an enum interface.
// The variants must be provided in the same order as the Rust enum variants.
// Each variant's BitcodeVariant() must return its index (0-based).
//
// Example:
//
//	bitcode.RegisterEnum[Shape](Circle{}, Rect{})
func RegisterEnum[T Enum](variants ...T) {
	ifaceType := reflect.TypeOf((*T)(nil)).Elem()
	reg := &enumRegistry{
		variants: make([]reflect.Type, len(variants)),
	}
	for i, v := range variants {
		reg.variants[i] = reflect.TypeOf(v)
		// Validate variant index matches registration order.
		if v.BitcodeVariant() != uint8(i) {
			panic(fmt.Sprintf("bitcode: RegisterEnum: variant %T has BitcodeVariant()=%d, expected %d",
				v, v.BitcodeVariant(), i))
		}
	}
	enumRegistryMap.Store(ifaceType, reg)
}

// getEnumRegistry returns the registry for the given interface type, or nil if not registered.
func getEnumRegistry(ifaceType reflect.Type) *enumRegistry {
	v, ok := enumRegistryMap.Load(ifaceType)
	if !ok {
		return nil
	}
	return v.(*enumRegistry)
}
