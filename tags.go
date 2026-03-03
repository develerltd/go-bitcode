package bitcode

import (
	"reflect"
	"strings"
	"sync"
)

// fieldInfo holds cached metadata about a struct field.
type fieldInfo struct {
	index int    // field index in the struct
	name  string // field name
	skip  bool   // bitcode:"skip" — encode as zero, decode as zero
}

// structFields returns the exported fields of a struct type, respecting bitcode tags.
// Fields tagged with bitcode:"-" are completely ignored.
// Fields tagged with bitcode:"skip" are included but always encode as zero value.
func structFields(t reflect.Type) []fieldInfo {
	return cachedStructFields(t)
}

var structFieldsCache sync.Map

func cachedStructFields(t reflect.Type) []fieldInfo {
	if v, ok := structFieldsCache.Load(t); ok {
		return v.([]fieldInfo)
	}

	var fields []fieldInfo
	for i := range t.NumField() {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}

		tag := f.Tag.Get("bitcode")
		if tag == "-" {
			continue
		}

		fi := fieldInfo{
			index: i,
			name:  f.Name,
		}

		if tag != "" {
			parts := strings.Split(tag, ",")
			for _, p := range parts {
				if p == "skip" {
					fi.skip = true
				}
			}
		}

		fields = append(fields, fi)
	}

	structFieldsCache.Store(t, fields)
	return fields
}
