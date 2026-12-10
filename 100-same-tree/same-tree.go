// Package sametree is LeetCode problem 100, Same Tree.
//
// Check if two binary trees are structurally identical and have the same node values.
//
// https://leetcode.com/problems/same-tree/
//
// Given the roots of two binary trees p and q, write a function to check if they are the same or not.
//
// Two binary trees are considered the same if they are structurally identical, and the nodes have the same value.
//
// Constraints:
//
// - The number of nodes in both trees is in the range [0, 100].
// - -10^4 <= Node.val <= 10^4
package sametree

import "github.com/MarkRosemaker/leetcode-ds/binarytree"

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func isSameTree(p, q *TreeNode) bool {
	// Approach: Use a recursive function to compare the nodes and structure of both trees.
	return (p == nil && q == nil) ||
		(p != nil && q != nil && p.Val == q.Val &&
			isSameTree(p.Left, q.Left) && isSameTree(p.Right, q.Right))
}
