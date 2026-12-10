// Package reorderlist is LeetCode problem 143, Reorder List.
//
// Reorder a linked list to be in the form L0 → Ln → L1 → Ln-1 → L2 → Ln-2 → …
//
// https://leetcode.com/problems/reorder-list/
//
// You are given the head of a singly linked-list. The list can be represented as:
//
//	L_0 → L_1 → … → L_(n - 1) → L_n
//
// Reorder the list to be on the following form:
//
//	L_0 → L_n → L_1 → L_(n - 1) → L_2 → L_(n - 2) → …
//
// You may not modify the values in the list's nodes. Only nodes themselves may be changed.
//
// Constraints:
//
// - The number of nodes in the list is in the range [1, 5 * 10^4].
// - 1 <= Node.val <= 1000
package reorderlist

import (
	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func reorderList(head *ListNode) {
	// Approach: Use a recursive approach to reorder the list by switching nodes.
	// O(n) - find the middle of the list
	mid := getMidNode(head)
	// O(n) - reverse the second half
	second := reverse(mid)

	// O(n) - merge the two halves
	for head != nil && second != nil && head != mid {
		head.Next, second.Next, mid.Next = second, head.Next, second.Next
		head, second = second.Next, mid.Next
	}
}

// Using the slow and fast pointer technique, we find the midpoint of the linked list.
func getMidNode(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow, fast = slow.Next, fast.Next.Next
	}

	return slow
}

func reverse(h *ListNode) *ListNode {
	var head *ListNode
	for h.Next != nil {
		head, h.Next, h.Next.Next = h.Next, h.Next.Next, head
	}

	return head
}
