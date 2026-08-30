package collection

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/exp/constraints"
)

func TestStack(t *testing.T) {
	stack := NewStack[int](20)
	stack.Push(2)

	pek, ok := stack.Peek()
	assert.True(t, ok)
	assert.Equal(t, pek, 2)
	assert.Equal(t, stack.Len(), 1)

	first, ok := stack.Pop()
	assert.True(t, ok)
	assert.Equal(t, first, 2)
	assert.Equal(t, stack.Len(), 0)
}
func TestIter(t *testing.T) {
	stack := NewStack[int](20)
	for i := 0; i < 15; i++ {
		stack.Push(i)
	}
	for ele := range stack.Iter() {
		fmt.Printf("%d\t", ele)
	}
}
func TestFilterAndMap(t *testing.T) {
	stack := NewStack[int](20)

	max := 15
	for i := 0; i < max; i++ {
		stack.Push(i)
	}

	fStack := stack.Filter(func(i int) bool {
		if i < 10 {
			return false
		}
		return true
	})
	// fmt.Print(fStack.Len())
	printStack(fStack)

	sStack := fStack.MapTo(func(i int) string {
		return strconv.Itoa(i) + "c"
	})
	printStack(sStack)
}
func printStack[T constraints.Ordered](s Stack[T]) {
	for _, v := range s.data {
		fmt.Printf("%v\t", v)
	}
	fmt.Println()
}
