package deque

type Deque[T any] struct {
	data        []T
	front, size int
}

func New[T any](capacity int) *Deque[T] {
	if capacity < 1 {
		capacity = 8
	}
	return &Deque[T]{data: make([]T, capacity), front: 0, size: 0}
}

func (d *Deque[T]) PushFront(value T) {
	if d.size == len(d.data) {
		d.resize()
	}

	d.front = (d.front - 1 + len(d.data)) % len(d.data)

	d.data[d.front] = value
	d.size++
}

func (d *Deque[T]) PushBack(value T) {
	if d.size == len(d.data) {
		d.resize()
	}

	tail := (d.front + d.size) % len(d.data)

	d.data[tail] = value
	d.size++
}

func (d *Deque[T]) Front() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}
	return d.data[d.front], true
}

func (d *Deque[T]) PopFront() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}

	var zero T
	popped := d.data[d.front]
	d.data[d.front] = zero
	d.front = (d.front + 1) % len(d.data)
	d.size--

	return popped, true
}

func (d *Deque[T]) PopBack() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}

	var zero T
	tail := (d.front + d.size - 1) % len(d.data)
	popped := d.data[tail]
	d.data[tail] = zero
	d.size--

	return popped, true
}

func (d *Deque[T]) Back() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}
	tail := (d.front + d.size - 1) % len(d.data)
	return d.data[tail], true
}

func (d *Deque[T]) Len() int {
	if d == nil {
		return 0
	}
	return d.size
}

func (d *Deque[T]) IsEmpty() bool {
	return d.Len() == 0
}

func (d *Deque[T]) Clear() {
	d.data = make([]T, len(d.data))
	d.front = 0
	d.size = 0
}

func (d *Deque[T]) resize() {
	newData := make([]T, len(d.data)*2)

	for i := range d.data {
		newData[i] = d.get(i)
	}
	d.data = newData
	d.front = 0
}

// get(i) return the i-1 th element of the deque
func (d *Deque[T]) get(i int) T {
	return d.data[(d.front+i)%len(d.data)]
}
