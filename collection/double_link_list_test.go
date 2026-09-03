package collection

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPush(t *testing.T) {
	ll := NewDoublyLinkedList[string]()

	ll.PushFront("a")
	ll.PushFront("b")
	ll.PushFront("c")

	assert.Equal(t, ll.Size(), 3)
	assert.False(t, ll.IsEmpty())
	// printLinkedList(ll)

	ll.PushBack("d")
	ll.PushBack("e")
	ll.PushBack("f")
	assert.Equal(t, ll.Size(), 6)
	assert.False(t, ll.IsEmpty())

	printLinkedList(t, ll)
}
func TestFindAndGetAt(t *testing.T) {
	ll := NewDoublyLinkedList[string]()

	ll.PushFront("a")
	ll.PushFront("b")
	ll.PushFront("c")

	assert.Equal(t, ll.Find("b", func(s1, s2 string) bool {
		if s1 == s2 {
			return true
		}
		return false
	}), 1)
	assert.Equal(t, ll.GetAt(1), "b")
	assert.Equal(t, ll.GetAt(2), "a")

	assert.Equal(t, ll.Size(), 3)
	assert.False(t, ll.IsEmpty())
	// printLinkedList(ll)
	printLinkedList(t, ll)
}

func TestRemove(t *testing.T) {
	ll := NewDoublyLinkedList[int]()
	ll.PushFront(1)
	ll.PushFront(2)
	ll.PushFront(3)
	ll.PushFront(4)
	ll.PushFront(5)

	printLinkedList(t, ll)
	head := ll.RemoveHead()
	assert.Equal(t, head, 5)
	// assert.Equal(t, ll.Size(), 1)
	printLinkedList(t, ll)
	ll.RemoveFirst(2, func(cur, v int) bool {
		if cur == v {
			return true
		}
		return false
	})
	assert.Equal(t, ll.Size(), 3)
	printLinkedList(t, ll)

	ll.RemoveTail()
	assert.Equal(t, ll.Size(), 2)
	printLinkedList(t, ll)
}

func TestFrontAndBack(t *testing.T) {
	ll := NewDoublyLinkedList[string]()

	ll.PushFront("a")
	ll.PushFront("b")
	ll.PushFront("c")

	assert.Equal(t, ll.Front(), "c")
	assert.Equal(t, ll.Back(), "a")
	assert.Equal(t, ll.Size(), 3)
	assert.False(t, ll.IsEmpty())
	// printLinkedList(ll)
	printLinkedList(t, ll)
}
func TestClear(t *testing.T) {
	ll := NewDoublyLinkedList[string]()

	ll.PushFront("a")
	ll.PushFront("b")
	ll.PushFront("c")

	assert.Equal(t, ll.Size(), 3)
	assert.False(t, ll.IsEmpty())
	// printLinkedList(ll)
	printLinkedList(t, ll)

	ll.Clear()

	assert.Equal(t, ll.Size(), 0)
	assert.True(t, ll.IsEmpty())
}
func printLinkedList[V any](t *testing.T, ll *DoublyLinkedList[V]) {
	for n := range ll.Iter() {
		fmt.Printf("%v\t", n)
	}
	fmt.Println()
}
