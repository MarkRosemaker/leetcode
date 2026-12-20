// Package mergeinbetweenlinkedlists is LeetCode problem 1669, Merge In Between Linked Lists.
//
// Replace the nodes of list1 from position a to b with list2.
//
// https://leetcode.com/problems/merge-in-between-linked-lists/
//
// You are given two linked lists: list1 and list2 of sizes n and m respectively.
//
// Remove list1's nodes from the a^th node to the b^th node, and put list2 in their place.
//
// The blue edges and nodes in the following figure indicate the result:
//
// fig1.png
//
// Build the result list and return its head.
//
// Constraints:
//
// - 3 <= list1.length <= 10^4
// - 1 <= a <= b < list1.length - 1
// - 1 <= list2.length <= 10^4
package mergeinbetweenlinkedlists

import "github.com/MarkRosemaker/leetcode-ds/linkedlist"

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func mergeInBetween(list1 *ListNode, a, b int, list2 *ListNode) *ListNode {
	// Approach: Walk to the nodes before a and after b, link the first to list2's head and list2's tail to the second.
	// Find the a node
	aNode := list1
	for range a - 1 {
		aNode = aNode.Next
	}

	// Find the b node
	bNode := aNode
	for range b - a + 2 {
		bNode = bNode.Next
	}

	// Attach list2 to the a node
	aNode.Next = list2

	// Attach b node to the tail of list2
	tail := list2
	for tail.Next != nil {
		tail = tail.Next
	}

	tail.Next = bNode

	return list1
}
