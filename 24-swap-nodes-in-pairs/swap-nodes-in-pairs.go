// Package swapnodesinpairs is LeetCode problem 24, Swap Nodes in Pairs.
//
// Swap every two adjacent nodes of a linked list without changing their values.
//
// https://leetcode.com/problems/swap-nodes-in-pairs/
//
// Given a linked list, swap every two adjacent nodes and return its head. You must solve the problem without modifying the values in the list's nodes (i.e., only nodes themselves may be changed.)
//
// Constraints:
//
// - The number of nodes in the list is in the range [0, 100].
// - 0 <= Node.val <= 100
package swapnodesinpairs

import "github.com/MarkRosemaker/leetcode-ds/linkedlist"

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func swapPairs(head *ListNode) *ListNode {
	// Approach: Walk the list with a dummy head, swapping each pair of nodes by reassigning their pointers in one step.
	dummy := &ListNode{Next: head}
	for prev, cur := dummy, head; cur != nil && cur.Next != nil; cur = cur.Next {
		// Swap the nodes and update pointers
		prev, prev.Next, cur.Next, cur.Next.Next = cur, cur.Next, cur.Next.Next, cur
	}

	return dummy.Next
}

func swapPairsRecursive(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}

	head, head.Next.Next, head.Next = head.Next, head, swapPairsRecursive(head.Next.Next)

	return head
}
