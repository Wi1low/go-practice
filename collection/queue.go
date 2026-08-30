package collection

import (
	"iter"

	"golang.org/x/exp/constraints"
)

type Queue[T constraints.Ordered] struct {
	data []T
	head int
	tail int
}

func NewQueue[T constraints.Ordered](size int) *Queue[T] {
	return &Queue[T]{
		data: make([]T, 0, size),
		head: 0,
		tail: 0,
	}
}

func (q *Queue[T]) Enqueue(v T) {
	// q.data[q.tail] = v
	q.data = append(q.data, v)
	q.tail++
}

func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if q.Len() <= 0 {
		return zero, false
	}

	ele := q.data[q.head]
	q.head++

	return ele, true
}

func (q Queue[T]) Len() int {
	return q.tail - q.head
}
func (q Queue[T]) Iter() iter.Seq[T] {
	return func(yield func(v T) bool) {
		for i := q.head; i < q.tail; i++ {
			if !yield(q.data[i]) {
				return
			}
		}
	}
}
