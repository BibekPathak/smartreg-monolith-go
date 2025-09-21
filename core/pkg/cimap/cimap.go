package cimap

import (
	"encoding/json"
	"strings"
)

type CaseInsensitiveMap[T any] struct {
	data     map[string]T      // normalized key -> value
	original map[string]string // normalized key -> original key
}

func NewCaseInsensitiveMap[T any]() *CaseInsensitiveMap[T] {
	return &CaseInsensitiveMap[T]{
		data:     make(map[string]T),
		original: make(map[string]string),
	}
}

// Store inserts or updates a value with the given key.
func (m *CaseInsensitiveMap[T]) Set(key string, value T) {
	nk := strings.ToLower(key)
	m.data[nk] = value
	m.original[nk] = key
}

// Load retrieves a value by key (case-insensitive).
func (m *CaseInsensitiveMap[T]) Get(key string) (T, bool) {
	nk := strings.ToLower(key)
	val, ok := m.data[nk]
	return val, ok
}

// Delete removes a key (case-insensitive).
func (m *CaseInsensitiveMap[T]) Delete(key string) {
	nk := strings.ToLower(key)
	delete(m.data, nk)
	delete(m.original, nk)
}

// Range iterates over all keys and values (preserves original keys).
func (m *CaseInsensitiveMap[T]) Range(f func(key string, value T) bool) {
	for nk, v := range m.data {
		origKey := m.original[nk]
		if !f(origKey, v) {
			break
		}
	}
}

// -------- JSON Handling --------

func (m *CaseInsensitiveMap[T]) UnmarshalJSON(b []byte) error {
	temp := make(map[string]json.RawMessage)
	if err := json.Unmarshal(b, &temp); err != nil {
		return err
	}
	if m.data == nil {
		m.data = make(map[string]T)
		m.original = make(map[string]string)
	}
	for origKey, raw := range temp {
		nk := strings.ToLower(origKey)
		var v T
		if err := json.Unmarshal(raw, &v); err != nil {
			return err
		}
		m.data[nk] = v
		m.original[nk] = origKey
	}
	return nil
}

// MarshalJSON preserves original keys' case
func (m *CaseInsensitiveMap[T]) MarshalJSON() ([]byte, error) {
	out := make(map[string]T, len(m.data))
	for nk, v := range m.data {
		origKey := m.original[nk]
		out[origKey] = v
	}
	return json.Marshal(out)
}
