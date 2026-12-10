// Package removenthnodefromendoflist is LeetCode problem 19, Remove Nth Node From End of List.
//
// Remove the nth node from the end of a linked list.
//
// https://leetcode.com/problems/remove-nth-node-from-end-of-list/
//
// Given the head of a linked list, remove the n^th node from the end of the list and return its head.
//
// Constraints:
//
// - The number of nodes in the list is sz.
// - 1 <= sz <= 30
// - 0 <= Node.val <= 100
// - 1 <= n <= sz
//
// Follow up: Could you do this in one pass?
package removenthnodefromendoflist

import (
	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	// Approach: Two pointers. Move right pointer to end, then move both until right is at end. Remove node.
	// Create a dummy node to handle edge cases (e.g., removing the head)
	dummy := &ListNode{Next: head}

	// Initialize fast and slow pointers
	fast := dummy
	slow := dummy

	// Move the fast pointer n steps ahead
	for range n {
		fast = fast.Next
	}

	// Move both pointers until fast reaches the end
	for fast.Next != nil {
		fast = fast.Next
		slow = slow.Next
	}

	// Remove the nth node from the end
	slow.Next = slow.Next.Next

	return dummy.Next
}
