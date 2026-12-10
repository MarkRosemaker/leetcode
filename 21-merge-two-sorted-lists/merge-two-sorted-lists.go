// Package mergetwosortedlists is LeetCode problem 21, Merge Two Sorted Lists.
//
// Merge two sorted linked lists.
//
// https://leetcode.com/problems/merge-two-sorted-lists/
//
// You are given the heads of two sorted linked lists list1 and list2.
//
// Merge the two lists into one sorted list. The list should be made by splicing together the nodes of the first two lists.
//
// Return the head of the merged linked list.
//
// Constraints:
//
// - The number of nodes in both lists is in the range [0, 50].
// - -100 <= Node.val <= 100
// - Both list1 and list2 are sorted in non-decreasing order.
package mergetwosortedlists

import "github.com/MarkRosemaker/leetcode-ds/linkedlist"

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func mergeTwoLists(list1, list2 *ListNode) *ListNode {
	// Approach: Recursively merge by comparing node values, return the smaller node as head.
	// if one list is empty, we can just return the other one
	if list1 == nil {
		return list2
	}

	if list2 == nil {
		return list1
	}

	if list1.Val > list2.Val {
		// wrong order, take the second list as head and append the rest
		list2.Next = mergeTwoLists(list1, list2.Next)
		return list2
	}

	// correct order, append the rest
	list1.Next = mergeTwoLists(list1.Next, list2)

	return list1
}
