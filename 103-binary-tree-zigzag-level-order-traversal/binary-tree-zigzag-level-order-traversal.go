// Package binarytreezigzaglevelordertraversal is LeetCode problem 103, Binary Tree Zigzag Level Order Traversal.
//
// Return the zigzag level order traversal of a binary tree's node values.
//
// https://leetcode.com/problems/binary-tree-zigzag-level-order-traversal/
//
// Given the root of a binary tree, return the zigzag level order traversal of its nodes' values. (i.e., from left to right, then right to left for the next level and alternate between).
//
// Constraints:
//
// - The number of nodes in the tree is in the range [0, 2000].
// - -100 <= Node.val <= 100
package binarytreezigzaglevelordertraversal

import (
	"slices"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func zigzagLevelOrder(root *TreeNode) [][]int {
	// Approach: Collect values per level with a depth-first traversal, then reverse every odd level.
	res := [][]int{}

	// construct level order
	var dp func(n *TreeNode, level int)

	dp = func(n *TreeNode, level int) {
		if n == nil {
			return
		}

		// make sure the result slice is long enough
		if len(res) == level {
			res = append(res, []int{})
		}

		// append the value to the level order
		res[level] = append(res[level], n.Val)

		// add the next level
		dp(n.Left, level+1)
		dp(n.Right, level+1)
	}

	dp(root, 0)

	// make it zigzag
	for i := range len(res) / 2 {
		slices.Reverse(res[2*i+1])
	}

	return res
}
