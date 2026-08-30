package collection

import (
	"iter"
	"slices"

	"golang.org/x/exp/constraints"
)

type Collection[T any] interface {
	Iter() iter.Seq[T]
	Len() int
}

func Sort[T constraints.Ordered](s []T) []T {
	dst := make([]T, len(s))
	copy(dst, s)

	slices.SortFunc(dst, func(a, b T) int {
		if a < b {
			return -1
		} else if a == b {
			return 0
		} else {
			return 1
		}

	})
	return dst
}
func Dedup[T comparable](s []T) []T {
	set := NewSet[T](len(s))
	result := make([]T, 0, len(s))

	for _, v := range s {
		set.Add(v)
	}
	for _, v := range s {
		if set.Contains(v) {
			result = append(result, v)
			set.Remove(v)
		}
	}
	return result
}
func GroupBy[T any, K comparable](s []T, keyFunc func(T) K) map[K][]T {
	result := make(map[K][]T, len(s))
	for _, k := range s {
		key := keyFunc(k)
		_, ok := result[key]

		if !ok {
			result[key] = make([]T, 0, len(s)/2)
		}

		result[key] = append(result[key], k)
	}
	return result
}
