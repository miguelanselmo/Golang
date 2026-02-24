package json

import (
	"encoding/json"
)

type DefaultUnmarshaler[T any, PT interface{ *T }] struct{}

func (DefaultUnmarshaler[T, PT]) Unmarshal(data []byte, v PT) error {
	return json.Unmarshal(data, v)
}

func NewDefaultUnmarshaler[T any, PT interface{ *T }]() DefaultUnmarshaler[T, PT] {
	return DefaultUnmarshaler[T, PT]{}
}

type DefaultMarshaler[T any, PT interface{ *T }] struct{}

func (DefaultMarshaler[T, PT]) Marshal(v T) ([]byte, error) {
	return json.Marshal(v)
}

func NewDefaultMarshaler[T any, PT interface{ *T }]() DefaultMarshaler[T, PT] {
	return DefaultMarshaler[T, PT]{}
}
