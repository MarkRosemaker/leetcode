// Package maximumdifferencebetweennodeandancestor is LeetCode problem 1026, Maximum Difference Between Node and Ancestor.
//
// Return the maximum difference between the values of a node and one of its ancestors in a binary tree.
//
// https://leetcode.com/problems/maximum-difference-between-node-and-ancestor/
//
// Given the root of a binary tree, find the maximum value v for which there exist different nodes a and b where v = |a.val - b.val| and a is an ancestor of b.
//
// A node a is an ancestor of b if either: any child of a is equal to b or any child of a is an ancestor of b.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [2, 5000].
// - 0 <= Node.val <= 10^5
package maximumdifferencebetweennodeandancestor

import (
	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func maxAncestorDiff(root *TreeNode) int {
	// Approach: Recurse down the tree carrying the minimum and maximum ancestor values, and take the largest difference to the current node.
	var dfs func(n *TreeNode, minA, maxA int) int

	dfs = func(n *TreeNode, minA, maxA int) int {
		if n == nil {
			return -1
		}

		// Update the minimum and maximum value for any ancestor
		minA = min(minA, n.Val)
		maxA = max(maxA, n.Val)

		return max(
			// Check the maximum difference between the current node and an ancestor
			diff(n.Val, minA), diff(n.Val, maxA),
			// Go deeper and check each child
			dfs(n.Left, minA, maxA), dfs(n.Right, minA, maxA),
		)
	}

	return dfs(root, root.Val, root.Val)
}

func diff(a, b int) int {
	if a < b {
		return b - a
	}

	return a - b
}
