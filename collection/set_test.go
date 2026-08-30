package collection

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSet(t *testing.T) {
	set := NewSet[int](64)

	set.Add(1)
	set.Add(1)
	set.Add(1)
	set.Add(2)
	set.Add(2)
	set.Add(3)
	set.Add(4)
	set.Add(5)
	assert.Equal(t, set.Len(), 5)

	set.Remove(2)
	assert.Equal(t, set.Len(), 4)

	assert.True(t, set.Contains(3))
	assert.False(t, set.Contains(2))
}
func TestSetToSliceAndIter(t *testing.T) {
	set := NewSet[int](64)

	set.Add(1)
	set.Add(1)
	set.Add(1)
	set.Add(2)
	set.Add(2)
	set.Add(3)
	set.Add(4)
	set.Add(5)

	for _, v := range set.ToSlice() {
		fmt.Printf("%d\t", v)
	}
	fmt.Println()
	for n := range set.Iter() {
		fmt.Printf("%d\t", n)
	}

}
