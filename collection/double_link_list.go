package collection

import (
	"iter"
)

// DoublyLinkedList
// head -> entry1 -> entry2 -> tail
type DoublyLinkedList[V any] struct {
	head *node[V]
	tail *node[V]
	size int
}

type node[V any] struct {
	value      V
	prev, next *node[V]
}

func NewDoublyLinkedList[V any]() *DoublyLinkedList[V] {
	var zero V
	head := &node[V]{value: zero}
	tail := &node[V]{value: zero}

	head.next = tail
	tail.prev = head

	return &DoublyLinkedList[V]{
		head: head,
		tail: tail,
		size: 0,
	}
}

// PushFront 头部插入
// before push:
//
//	head & tail -> nil(head next ptr point at tail and tail prev prt point at head)
//
// after push:
//
//	head -> entry1 -> tail
func (dll *DoublyLinkedList[V]) PushFront(v V) {
	e := &node[V]{value: v}

	e.next = dll.head.next
	e.prev = dll.head

	dll.head.next.prev = e
	dll.head.next = e

	dll.size++
}

// PushBack 尾部插入
func (dll *DoublyLinkedList[V]) PushBack(v V) {
	e := &node[V]{value: v}

	e.prev = dll.tail.prev
	e.next = dll.tail

	dll.tail.prev.next = e
	dll.tail.prev = e
	dll.size++
}

// InsertBefore 在已知的特定节点之前插入新节点
func (dll *DoublyLinkedList[V]) InsertBefore(v V) {
	// TODO
}

// InsertAfter 在已知的特定节点之后插入新节点
func (dll *DoublyLinkedList[V]) InsertAfter(v V) {
	// TODO
}

// insert the n to pos after
func (dll *DoublyLinkedList[V]) insert(pos, n *node[V]) error {

	// TODO
	return nil
}

// RemoveHead 移除链表中的第一个节点，并返回其数据或指针。
func (dll *DoublyLinkedList[V]) RemoveHead() V {
	// TODO
	var zero V
	if dll.IsEmpty() {
		return zero
	}
	v := dll.head.next.value
	dll.remove(dll.head.next)
	return v
}

// RemoveTail 移除链表中的最后一个节点
func (dll *DoublyLinkedList[V]) RemoveTail() V {
	// TODO
	var zero V
	if dll.IsEmpty() {
		return zero
	}
	v := dll.tail.prev.value
	dll.remove(dll.tail.prev)
	return v
}

// RemoveNode 直接删除已知位置的节点
// （关键优势：因为持有前驱指针，无需遍历查找前驱，时间复杂度为 O(1)）。
func (dll *DoublyLinkedList[V]) RemoveFirst(v V, fn func(cur, v V) bool) bool {

	if dll.IsEmpty() {
		return false
	}
	cur := dll.head.next
	for cur != dll.tail {
		// Saving cur.next if the cur would be deleted, or losing the next reference
		// next := cur.next
		if fn(cur.value, v) {
			dll.remove(cur)
			return true
		}
		cur = cur.next
		// cur = next
	}
	return false
}

func (dll *DoublyLinkedList[V]) remove(n *node[V]) {
	// fmt.Println("pre-remove")
	// fmt.Printf("remove %v and the ptr %p\n", n.value, n)
	// fmt.Printf("the prev var is %v and the ptr is %p\n", n.prev, n.prev)
	// fmt.Printf("the next var is %v and the ptr is %p\n", n.next, n.next)

	// if n == nil || n == dll.head || n == dll.tail {
	// 	panic("cannot remove nil or sentinel node")
	// }

	n.prev.next = n.next
	n.next.prev = n.prev

	n.prev = nil
	n.next = nil
	dll.size--
	// fmt.Println("post-remove")
	// for n := range dll.Iter() {
	// 	fmt.Printf("%v\t", n)
	// }
	// fmt.Println()
	// fmt.Println("post-remove done")
}

func (dll *DoublyLinkedList[V]) Iter() iter.Seq[V] {
	return func(yield func(V) bool) {
		cur := dll.head.next
		for cur != dll.tail {
			if !yield(cur.value) {
				return
			}
			cur = cur.next
		}
	}
}

// Front 查看但不移除链表头部的节点值。
func (dll *DoublyLinkedList[V]) Front() V {
	return dll.head.next.value
}

// Back 查看但不移除链表尾部的节点值。
func (dll *DoublyLinkedList[V]) Back() V {
	return dll.tail.prev.value
}

// Find 从头或尾开始遍历，查找特定数据值所在的节点位置（通常为 O(n)）。
func (dll *DoublyLinkedList[V]) Find(v V, equal func(V, V) bool) int {
	// from head
	cur := dll.head.next
	index := 0
	for cur != dll.tail {
		if equal(cur.value, v) {
			return index
		}
		cur = cur.next
		index++
	}
	return -1
}

// GetAt 通过循环移动到指定下标位置获取节点内容（通常为 O(n)）。
func (dll *DoublyLinkedList[V]) GetAt(index int) V {
	var zero V

	if index > dll.Size() {
		return zero
	}

	cur := dll.head.next
	for i := 0; i <= index; i++ {
		if i == index {
			return cur.value
		}
		cur = cur.next
	}

	return zero
}

// 检查链表长度是否为 0。
func (dll *DoublyLinkedList[V]) IsEmpty() bool {
	return dll.Size() == 0
}

// Size 返回当前链表存储的节点总数（通常维护一个计数器以 O(1) 返回）。
func (dll *DoublyLinkedList[V]) Size() int {
	return dll.size
}

// Clear 释放所有节点，重置链表为空状态。
func (dll *DoublyLinkedList[V]) Clear() {
	if dll.IsEmpty() {
		return
	}
	cur := dll.head.next
	// exclude head and tail
	for cur != dll.tail {
		node := cur
		cur = cur.next

		node.prev = nil
		node.next = nil
		node = nil
	}

	dll.head.next = dll.tail
	dll.tail.prev = dll.head
	dll.size = 0
}
