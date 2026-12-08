// Package jsonorder marshals values to JSON while matching JavaScript
// JSON.stringify key ordering on plain objects:
// integer-index keys ascending, then remaining string keys in insertion order.
package jsonorder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
)

// Object is an ordered JSON object with JS-like key serialization order.
type Object struct {
	Keys   []string
	Values map[string]any
}

// NewObject returns an empty ordered object.
func NewObject() *Object {
	return &Object{Values: make(map[string]any)}
}

// Set appends or replaces a key while preserving first-insertion order on append.
func (o *Object) Set(key string, value any) {
	if _, exists := o.Values[key]; !exists {
		o.Keys = append(o.Keys, key)
	}
	o.Values[key] = value
}

// Len returns the number of keys.
func (o *Object) Len() int { return len(o.Keys) }

// isJSIntegerIndex reports whether k is an ECMAScript CanonicalNumericIndexString
// for an array index (ToString(ToUint32(n)) === n and n < 2^32-1).
func isJSIntegerIndex(k string) (uint32, bool) {
	if k == "" {
		return 0, false
	}
	// Leading zeros are not canonical except "0".
	if len(k) > 1 && k[0] == '0' {
		return 0, false
	}
	for i := 0; i < len(k); i++ {
		if k[i] < '0' || k[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseUint(k, 10, 32)
	if err != nil {
		return 0, false
	}
	if n >= math.MaxUint32 { // 2^32-1 excluded
		return 0, false
	}
	return uint32(n), true
}

func jsKeyOrder(keys []string) []string {
	type idxKey struct {
		n   uint32
		key string
	}
	var indexed []idxKey
	var rest []string
	for _, k := range keys {
		if n, ok := isJSIntegerIndex(k); ok {
			indexed = append(indexed, idxKey{n: n, key: k})
			continue
		}
		rest = append(rest, k)
	}
	sort.Slice(indexed, func(i, j int) bool { return indexed[i].n < indexed[j].n })
	out := make([]string, 0, len(keys))
	for _, ik := range indexed {
		out = append(out, ik.key)
	}
	out = append(out, rest...)
	return out
}

// MarshalJSON implements json.Marshaler with JavaScript JSON.stringify key order.
func (o *Object) MarshalJSON() ([]byte, error) {
	if o == nil {
		return []byte("null"), nil
	}
	keys := jsKeyOrder(o.Keys)
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return nil, err
		}
		buf.Write(kb)
		buf.WriteByte(':')
		vb, err := json.Marshal(o.Values[k])
		if err != nil {
			return nil, fmt.Errorf("key %q: %w", k, err)
		}
		buf.Write(vb)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// MarshalIndent produces JSON with the given prefix and indent, preserving JS key order.
func MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, raw, prefix, indent); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
