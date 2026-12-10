// Package binarytreelevelordertraversal is LeetCode problem 102, Binary Tree Level Order Traversal.
//
// Return the level order traversal of a binary tree's nodes' values (from left to right, level by level).
//
// https://leetcode.com/problems/binary-tree-level-order-traversal/
//
// Given the root of a binary tree, return the level order traversal of its nodes' values. (i.e., from left to right, level by level).
//
// Constraints:
//
// - The number of nodes in the tree is in the range [0, 2000].
// - -1000 <= Node.val <= 1000
package binarytreelevelordertraversal

import (
	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func levelOrder(root *TreeNode) [][]int {
	// Approach: Use a breadth-first search (BFS) approach with a queue to traverse the tree level by level.
	return dp(root, nil, 0)
}

func dp(n *TreeNode, out [][]int, level int) [][]int {
	if n == nil {
		return out
	}

	if len(out) == level {
		// it's the first value to be added
		out = append(out, []int{n.Val})
	} else {
		// append the value to the other values for this level
		out[level] = append(out[level], n.Val)
	}

	level++

	return dp(n.Right, dp(n.Left, out, level), level)
}
