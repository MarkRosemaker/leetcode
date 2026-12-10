// Package binarytreemaximumpathsum is LeetCode problem 124, Binary Tree Maximum Path Sum.
//
// Return the maximum path sum of any non-empty path in a binary tree.
//
// https://leetcode.com/problems/binary-tree-maximum-path-sum/
//
// A path in a binary tree is a sequence of nodes where each pair of adjacent nodes in the sequence has an edge connecting them. A node can only appear in the sequence at most once. Note that the path does not need to pass through the root.
//
// The path sum of a path is the sum of the node's values in the path.
//
// Given the root of a binary tree, return the maximum path sum of any non-empty path.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [1, 3 * 10^4].
// - -1000 <= Node.val <= 1000
package binarytreemaximumpathsum

import (
	"math"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func maxPathSum(root *TreeNode) int {
	// Approach: Use DFS to calculate the maximum path sum for each node, considering both left and right subtrees.
	sum, _ := maxPathSumAndTouching(root)
	return sum
}

// maxPathSumAndTouching returns the maximum path sum of the node
// and also the maximum sum of the paths touching the node itself.
func maxPathSumAndTouching(n *TreeNode) (int, int) {
	if n == nil {
		// If the node is nil, no path is possible so we signal it as the lowest possible sum.
		// The sum of touching paths is 0, signaling that this node does not add anything.
		return math.MinInt, 0
	}

	lSum, lSumTouching := maxPathSumAndTouching(n.Left)
	rSum, rSumTouching := maxPathSumAndTouching(n.Right)

	return max(n.Val+lSumTouching+rSumTouching, lSum, rSum),
		max(0, n.Val+max(0, lSumTouching, rSumTouching))
}
