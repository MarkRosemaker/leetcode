// Package convertsortedarraytobinarysearchtree is LeetCode problem 108, Convert Sorted Array to Binary Search Tree.
//
// Convert a sorted array into a height-balanced binary search tree.
//
// https://leetcode.com/problems/convert-sorted-array-to-binary-search-tree/
//
// Given an integer array nums where the elements are sorted in ascending order, convert it to a height-balanced binary search tree.
//
// Constraints:
//
// - 1 <= nums.length <= 10^4
// - -10^4 <= nums[i] <= 10^4
// - nums is sorted in a strictly increasing order.
package convertsortedarraytobinarysearchtree

import "github.com/MarkRosemaker/leetcode-ds/binarytree"

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func sortedArrayToBST(nums []int) *TreeNode {
	// Approach: Recurse on the middle element as the root, building the left and right subtrees from the two halves.
	if len(nums) == 0 {
		return nil
	}

	mid := len(nums) / 2

	return &TreeNode{
		Val:   nums[mid],
		Left:  sortedArrayToBST(nums[:mid]),
		Right: sortedArrayToBST(nums[mid+1:]),
	}
}
