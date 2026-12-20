// Package addtwonumbers is LeetCode problem 2, Add Two Numbers.
//
// Add two numbers stored as reversed digit linked lists and return the sum as a linked list.
//
// https://leetcode.com/problems/add-two-numbers/
//
// You are given two non-empty linked lists representing two non-negative integers. The digits are stored in reverse order, and each of their nodes contains a single digit. Add the two numbers and return the sum as a linked list.
//
// You may assume the two numbers do not contain any leading zero, except the number 0 itself.
//
// Constraints:
//
// - The number of nodes in each linked list is in the range [1, 100].
// - 0 <= Node.val <= 9
// - It is guaranteed that the list represents a number that does not have leading zeros.
package addtwonumbers

import (
	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
)

// ListNode is a node of a singly linked list, as LeetCode defines it.
type ListNode = linkedlist.Node[int]

func addTwoNumbers(l1, l2 *ListNode) *ListNode {
	// Approach: Walk both lists digit by digit, adding the digits and carry and appending each sum mod 10 as a new node.
	root := &ListNode{}
	cur := root

	sum := 0
	for {
		// add both numbers to the current sum
		if l1 != nil {
			sum += l1.Val
			l1 = l1.Next
		}

		if l2 != nil {
			sum += l2.Val
			l2 = l2.Next
		}

		// add a node with the current digit
		cur.Next = &ListNode{Val: sum % 10}
		cur = cur.Next
		sum /= 10 // save overflow

		if l1 == nil && l2 == nil {
			// append remaining overflow
			if sum > 0 {
				cur.Next = &ListNode{Val: sum}
			}

			return root.Next // discard leading zero
		}
	}
}
