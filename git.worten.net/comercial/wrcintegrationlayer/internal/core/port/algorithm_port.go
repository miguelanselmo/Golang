package port

type CustomUnmarshaler[T any] interface {
	UnmarshalJSON([]byte) error
	*T
}

type Unmarshaler[T any] interface {
	Unmarshal([]byte, *T) error
}

type Marshaler[T any] interface {
	Marshal(T) ([]byte, error)
}
