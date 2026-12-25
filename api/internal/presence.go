package internal

import (
	"encoding/json"
	"reflect"
	"strings"
	"sync"
)

// Presence records which fields of a struct had a value in the JSON it was decoded from, so that
// a null or missing number can be told apart from a zero. It is comparable, so that the structs
// that have one still are.
type Presence [2]uint64

// Has reports whether the field of T with the given JSON name had a value. It is false for
// unknown names.
func Has[T any](p Presence, name string) bool {
	i, ok := fieldBits(reflect.TypeFor[T]())[strings.ToLower(name)]
	return ok && p[i/64]&(1<<(i%64)) != 0
}

// DecodePresence returns the fields of T that are not null in a JSON object. A null object has none.
func DecodePresence[T any](data []byte) (Presence, error) {
	var p Presence
	var values map[string]json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil {
		return p, err
	}
	bits := fieldBits(reflect.TypeFor[T]())
	for name, value := range values {
		if i, ok := bits[strings.ToLower(name)]; ok && string(value) != "null" {
			p[i/64] |= 1 << (i % 64)
		}
	}
	return p, nil
}

var fieldBitsCache sync.Map // reflect.Type to map[string]int

// fieldBits returns the bit of each JSON field of a struct. Names are in lower case because
// encoding/json matches them case-insensitively.
func fieldBits(typ reflect.Type) map[string]int {
	if bits, ok := fieldBitsCache.Load(typ); ok {
		return bits.(map[string]int)
	}
	if typ.NumField() > 128 {
		panic("internal.Presence supports up to 128 fields: " + typ.String())
	}
	bits := make(map[string]int, typ.NumField())
	for i := range typ.NumField() {
		if name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ","); name != "" && name != "-" {
			bits[strings.ToLower(name)] = i
		}
	}
	fieldBitsCache.Store(typ, bits)
	return bits
}

// DecodeWithoutNulls decodes a JSON object of numbers, leaving out the null ones.
func DecodeWithoutNulls(data []byte) (map[string]float64, error) {
	var values map[string]*float64
	if err := json.Unmarshal(data, &values); err != nil || values == nil {
		return nil, err
	}
	numbers := make(map[string]float64, len(values))
	for key, value := range values {
		if value != nil {
			numbers[key] = *value
		}
	}
	return numbers, nil
}
