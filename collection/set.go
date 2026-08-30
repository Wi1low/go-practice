package collection

import (
	"iter"
)

type Set[T comparable] struct {
	data map[T]struct{}
}

func NewSet[T comparable](size int) *Set[T] {
	return &Set[T]{
		data: make(map[T]struct{}, size),
	}
}
func (s *Set[T]) Add(v T) {
	_, ok := s.data[v]
	if ok {
		return
	}
	s.data[v] = struct{}{}
}
func (s *Set[T]) Remove(v T) {
	_, ok := s.data[v]
	if !ok {
		return
	}
	delete(s.data, v)
}
func (s *Set[T]) Contains(v T) bool {
	_, ok := s.data[v]
	if ok {
		return true
	}
	return false
}
func (s *Set[T]) Len() int {
	return len(s.data)
}
func (s *Set[T]) ToSlice() []T {
	result := make([]T, 0, s.Len())
	for k := range s.data {
		result = append(result, k)
	}
	return result
}
func (s *Set[T]) Iter() iter.Seq[T] {
	return func(yield func(T) bool) {
		for k := range s.data {
			if !yield(k) {
				return
			}
		}
	}
}
