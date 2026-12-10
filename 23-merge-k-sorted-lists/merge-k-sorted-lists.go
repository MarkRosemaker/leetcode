// Package mergeksortedlists is LeetCode problem 23, Merge k Sorted Lists.
//
// Merge k sorted linked lists into one sorted linked list.
//
// https://leetcode.com/problems/merge-k-sorted-lists/
//
// You are given an array of k linked-lists lists, each linked-list is sorted in ascending order.
//
// Merge all the linked-lists into one sorted linked-list and return it.
//
// Constraints:
//
// - k == lists.length
// - 0 <= k <= 10^4
// - 0 <= lists[i].length <= 500
// - -10^4 <= lists[i][j] <= 10^4
// - lists[i] is sorted in ascending order.
// - The sum of lists[i].length will not exceed 10^4.
package mergeksortedlists

import (
	"container/heap"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func mergeKLists(lists []*ListNode) *ListNode {
	// Approach: Use a min-heap to keep track of the smallest current node among the lists, extract and add to result.
	// init heap
	h := make(Heap, len(lists))
	i := 0
	for _, n := range lists {
		// filter out empty lists
		if n == nil {
			continue
		}

		h[i] = &Item{node: n, index: i}
		i++
	}

	h = h[:i]
	heap.Init(&h)

	// node before the head
	pre := &ListNode{}

	n := pre
	for len(h) > 0 {
		// pop the smallest item
		next := heap.Pop(&h).(*Item).node

		// separate it from its list
		if next.Next != nil {
			heap.Push(&h, &Item{node: next.Next})
		}

		// append to result and move on
		n.Next = next
		n = n.Next
	}

	return pre.Next
}

// An Item is something we manage in a queue.
type Item struct {
	node *ListNode // The value of the item.
	// The index is maintained by the heap.Interface methods and is not used elsewhere in this implementation.
	index int // The index of the item in the heap.
}

// A Heap implements heap.Interface and holds Items.
type Heap []*Item

// Len implements heap.Interface.
func (h Heap) Len() int { return len(h) }

// Less implements heap.Interface.
func (h Heap) Less(i, j int) bool {
	// We want Pop to give us the lowest value.
	return h[i].node.Val < h[j].node.Val
}

// Swap implements heap.Interface.
func (h Heap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

// Push implements heap.Interface.
func (h *Heap) Push(x any) {
	n := len(*h)
	it := x.(*Item)
	it.index = n
	*h = append(*h, it)
}

// Pop implements heap.Interface.
func (h *Heap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // don't stop the GC from reclaiming the item eventually
	item.index = -1 // for safety
	*h = old[0 : n-1]

	return item
}
