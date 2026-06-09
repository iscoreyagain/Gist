package optional

type Optional[T any] struct {
	value    T
	hasValue bool
}

func Some[T any](v T) Optional[T] {
	return Optional[T]{value: v}
}
func None[T any]() Optional[T] {
	return Optional[T]{}
}

func (o Optional[T]) HasValue() bool {
	return o.hasValue
}

func (o Optional[T]) Value() (T, bool) {
	return o.value, o.hasValue
}

func (o Optional[T]) ValueOrDefault(defaultVal T) T {
	if !o.hasValue {
		return defaultVal
	}
	return o.value
}

func (o Optional[T]) Transform(f func(T) T) Optional[T] {
	if o.hasValue {
		return Some(f(o.value))
	}
	return o
}
