package collection

import (
	"iter"

	"golang.org/x/exp/constraints"
)

type Stack[T constraints.Ordered] struct {
	data []T
	top  int
}

func NewStack[T constraints.Ordered](size int) *Stack[T] {
	return &Stack[T]{
		data: make([]T, 0, size),
		top:  0,
	}
}

func (s *Stack[T]) Push(v T) {
	s.data = append(s.data, v)
	// s.data[s.Len()] = v
	s.top++
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if s.Len() == 0 {
		return zero, false
	}

	ele := s.data[s.Len()-1]
	s.top--
	return ele, true

}

func (s *Stack[T]) Peek() (T, bool) {
	var zero T
	if s.Len() == 0 {
		return zero, false
	}

	ele := s.data[s.Len()-1]
	return ele, true
}

func (s *Stack[T]) Len() int {
	return s.top
}
func (s *Stack[T]) Iter() iter.Seq[T] {
	i := s.Len() - 1
	return func(yield func(T) bool) {
		for ; i >= 0; i-- {
			if !yield(s.data[i]) {
				return
			}
		}
	}
}

func (s *Stack[T]) Filter(f func(T) bool) Stack[T] {
	stack := NewStack[T](s.Len())
	for i := 0; i < s.Len(); i++ {
		if f(s.data[i]) {
			stack.Push(s.data[i])
		}
	}
	// for _, v := range s.data {
	// 	if f(v) {
	// 		stack.Push(v)
	// 	}
	// }
	return *stack
}

func (s *Stack[T]) MapTo[U constraints.Ordered](f func(T) U) Stack[U] {
	stack := NewStack[U](s.Len())
	for i := 0; i < s.Len(); i++ {
		u := f(s.data[i])
		stack.Push(u)
	}
	// for _, v := range s.data {
	// 	u := f(v)
	// 	stack.Push(u)
	// }
	return *stack
}
