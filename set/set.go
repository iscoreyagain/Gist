package set

// Set represents a collection of unique values.
type Set[T comparable] struct {
	items map[T]struct{}
}

func New[T comparable]() *Set[T] {
	return &Set[T]{items: make(map[T]struct{})}
}

// FromSlice receive and convert the given slice into a new set containing
// UNIQUE elements.
func FromSlice[T comparable](values []T) *Set[T] {
	set := New[T]()
	for _, val := range values {
		set.items[val] = struct{}{}
	}

	return set
}

// Add inserts a new unique value into the set
func (s *Set[T]) Add(value T) {
	if s == nil {
		panic("set is nil - please create a new one first!")
	}
	s.items[value] = struct{}{}
}

// Remove removes value from the set.
func (s *Set[T]) Remove(value T) {
	if s == nil {
		return
	}

	delete(s.items, value)
}

// Contains check whether an element is present in the set.
func (s *Set[T]) Contains(value T) bool {
	if s == nil {
		return false
	}
	_, ok := s.items[value]
	return ok
}

// Len return the total number of elements belongs to a set
func (s *Set[T]) Len() int {
	if s == nil {
		return 0
	}
	return len(s.items)
}

func (s *Set[T]) IsEmpty() bool {
	return s.Len() == 0
}

func (s *Set[T]) Clear() {
	if s == nil {
		return
	}

	s.items = make(map[T]struct{})
}

func (s *Set[T]) Values() []T {
	if s == nil {
		return nil
	}

	values := make([]T, 0, s.Len())
	for value := range s.items {
		values = append(values, value)
	}

	return values
}

// O(n + m)
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	res := New[T]()

	for elem := range s.items {
		res.items[elem] = struct{}{}
	}

	for elem := range other.items {
		res.items[elem] = struct{}{}
	}
	return res
}

// O(min(n, m))
func (s *Set[T]) Intersection(other *Set[T]) *Set[T] {
	res := New[T]()

	if len(s.items) > len(other.items) {
		s, other = other, s
	}

	for elem := range s.items {
		if other.Contains(elem) {
			res.items[elem] = struct{}{}
		}
	}
	return res
}

func (s *Set[T]) Difference(other *Set[T]) *Set[T] {
	res := New[T]()

	for elem := range s.items {
		if !other.Contains(elem) {
			res.items[elem] = struct{}{}
		}
	}
	return res
}

func (s *Set[T]) Equal(other *Set[T]) bool {
	if len(s.items) != len(other.items) {
		return false
	}

	for elem := range s.items {
		if !other.Contains(elem) {
			return false
		}
	}

	return true
}

func (s *Set[T]) Clone() *Set[T] {
	res := New[T]()

	for elem := range s.items {
		res.items[elem] = struct{}{}
	}
	return res
}

func (s *Set[T]) IsSuperset(other *Set[T]) bool {
	if s.Len() < other.Len() {
		return false
	}

	for elem := range other.items {
		if !s.Contains(elem) {
			return false
		}
	}
	return true
}

func (s *Set[T]) IsSubset(other *Set[T]) bool {
	if other.Len() < s.Len() {
		return false
	}

	for elem := range s.items {
		if !other.Contains(elem) {
			return false
		}
	}

	return true
}

func (s *Set[T]) Any() (T, bool) {
	for elem := range s.items {
		return elem, true
	}

	var zero T
	return zero, false
}

func (s *Set[T]) Pop() (T, bool) {
	for elem := range s.items {
		delete(s.items, elem)
		return elem, true
	}

	var zero T
	return zero, false
}
