// Package insertionsortlist is LeetCode problem 147, Insertion Sort List.
//
// Sort a linked list using insertion sort.
//
// https://leetcode.com/problems/insertion-sort-list/
//
// Given the head of a singly linked list, sort the list using insertion sort, and return the sorted list's head.
//
// The steps of the insertion sort algorithm:
//
// 1. Insertion sort iterates, consuming one input element each repetition and growing a sorted output list.
// 2. At each iteration, insertion sort removes one element from the input data, finds the location it belongs within the sorted list and inserts it there.
// 3. It repeats until no input elements remain.
//
// The following is a graphical example of the insertion sort algorithm. The partially sorted list (black) initially contains only the first element in the list. One element (red) is removed from the input data and inserted in-place into the sorted list with each iteration.
//
// # Insertion-sort-example-300px.gif
//
// Constraints:
//
// - The number of nodes in the list is in the range [1, 5000].
// - -5000 <= Node.val <= 5000
package insertionsortlist

import (
	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func insertionSortList(head *ListNode) *ListNode {
	// Approach: Use insertion sort with a dummy head, extending the sorted part when in order or inserting the node after scanning from the head.
	// Create a dummy node to act as the new head of the sorted list.
	// This simplifies edge cases when inserting at the head.
	dummy := &ListNode{Next: head}
	lastSorted := head // Points to the last node in the sorted portion.

	for input := head.Next; input != nil; input = lastSorted.Next {
		// If the current node is already in the correct position, move lastSorted forward.
		if input.Val >= lastSorted.Val {
			lastSorted = input
			continue
		}

		// Otherwise, find the correct position to insert the current node in the sorted part.
		prev := dummy
		for prev.Next.Val < input.Val {
			prev = prev.Next
		}

		// Remove input from its current position.
		lastSorted.Next = input.Next

		// Insert input after prev.
		prev.Next, input.Next = input, prev.Next
	}

	return dummy.Next
}
