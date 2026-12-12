package utils

import "container/heap"

// PriorityQueue is a min-heap of values of type T, ordered by a less function
// given to [NewPriorityQueue]. Pop always returns the smallest value.
//
// Push and Pop are O(log n), and Peek and Len are O(1). Values that compare
// equal come out in no fixed order; to make the order stable, compare a second
// field in less.
//
// The zero value is not usable: create queues with [NewPriorityQueue].
type PriorityQueue[T any] struct {
	h pqHeap[T]
}

// NewPriorityQueue returns an empty queue that orders values with less.
// less(a, b) must report whether a comes out before b. For a max-heap, invert
// the comparison.
//
//	pq := NewPriorityQueue(func(a, b State) bool { return a.Cost < b.Cost })
func NewPriorityQueue[T any](less func(a, b T) bool) *PriorityQueue[T] {
	return &PriorityQueue[T]{h: pqHeap[T]{less: less}}
}

// Push adds v to the queue.
func (pq *PriorityQueue[T]) Push(v T) {
	heap.Push(&pq.h, v)
}

// Pop removes and returns the smallest value. It panics if the queue is empty.
func (pq *PriorityQueue[T]) Pop() T {
	return heap.Pop(&pq.h).(T)
}

// Peek returns the smallest value without removing it. It panics if the queue
// is empty.
func (pq *PriorityQueue[T]) Peek() T {
	return pq.h.items[0]
}

// Len returns the number of values in the queue.
func (pq *PriorityQueue[T]) Len() int {
	return len(pq.h.items)
}

// pqHeap implements heap.Interface. Only container/heap calls its Push and
// Pop; callers use the PriorityQueue methods.
type pqHeap[T any] struct {
	items []T
	less  func(a, b T) bool
}

func (h pqHeap[T]) Len() int           { return len(h.items) }
func (h pqHeap[T]) Less(i, j int) bool { return h.less(h.items[i], h.items[j]) }
func (h pqHeap[T]) Swap(i, j int)      { h.items[i], h.items[j] = h.items[j], h.items[i] }

func (h *pqHeap[T]) Push(x any) {
	h.items = append(h.items, x.(T))
}

func (h *pqHeap[T]) Pop() any {
	n := len(h.items)
	v := h.items[n-1]
	var zero T
	h.items[n-1] = zero // drop the reference so the GC can free it
	h.items = h.items[:n-1]

	return v
}
