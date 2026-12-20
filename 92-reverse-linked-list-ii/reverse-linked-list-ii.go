// Package reverselinkedlistii is LeetCode problem 92, Reverse Linked List II.
//
// Reverse the nodes of a linked list from position left to position right.
//
// https://leetcode.com/problems/reverse-linked-list-ii/
//
// Given the head of a singly linked list and two integers left and right where left <= right, reverse the nodes of the list from position left to position right, and return the reversed list.
//
// Constraints:
//
// - The number of nodes in the list is n.
// - 1 <= n <= 500
// - -500 <= Node.val <= 500
// - 1 <= left <= right <= n
//
// Follow up: Could you do it in one pass?
package reverselinkedlistii

import (
	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func reverseBetween(head *ListNode, left, right int) *ListNode {
	// Approach: Walk to the node before the left position, reverse the next sublist in place, and stitch it back between both ends.
	// Exit early if we don't need to make changes
	if left == right {
		return head
	}

	// Place dummy node before the head
	preHead := &ListNode{Next: head}

	// Find the node before the left node
	n := preHead
	for range left - 1 {
		n = n.Next
	}

	preLeft := n

	// Move on to the left node itself
	n = n.Next
	leftNode := n

	// Reverse the nodes from left to right
	var reversedHead *ListNode // header of the reversed list
	for range right - left + 1 {
		// Reverse the sublist:
		// - Move n to the front of the reversed list (reversedHead)
		// - Update n.Next to point to the current reversedHead
		// - Advance n to the next node in the original list
		reversedHead, n.Next, n = n, reversedHead, n.Next
	}

	// Stitch the reversed list into the rest
	preLeft.Next = reversedHead
	leftNode.Next = n

	return preHead.Next
}
