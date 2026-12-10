// Package reverselinkedlist is LeetCode problem 206, Reverse Linked List.
//
// Reverse a singly linked list and return the reversed list.
//
// https://leetcode.com/problems/reverse-linked-list/
//
// Given the head of a singly linked list, reverse the list, and return the reversed list.
//
// Constraints:
//
// - The number of nodes in the list is the range [0, 5000].
// - -5000 <= Node.val <= 5000
//
// Follow up: A linked list can be reversed either iteratively or recursively. Could you implement both?
package reverselinkedlist

import (
	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func reverseList(h *ListNode) *ListNode {
	// Approach: Reverse the linked list iteratively by reassigning the next pointers of each node.
	// an empty list or a list with one element is its own reversion
	if h == nil || h.Next == nil {
		return h
	}

	n := h.Next
	h.Next = nil

	for n.Next != nil {
		n, h = h, n
		n, h.Next = h.Next, n
	}

	n.Next = h

	return n
}
