package collection

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQueue(t *testing.T) {
	q := NewQueue[int](20)

	q.Enqueue(1)
	q.Enqueue(2)
	q.Enqueue(3)
	q.Enqueue(4)
	q.Enqueue(5)
	assert.Equal(t, 5, q.Len())

	q.Dequeue()
	q.Dequeue()
	assert.Equal(t, 3, q.Len())

	for ele := range q.Iter() {
		fmt.Printf("%d\t", ele)
	}
}
