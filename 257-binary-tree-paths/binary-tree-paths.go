// Package binarytreepaths is LeetCode problem 257, Binary Tree Paths.
//
// Return all root-to-leaf paths of a binary tree.
//
// https://leetcode.com/problems/binary-tree-paths/
//
// You are given the root of a binary tree.
//
// Return all root-to-leaf paths in any order.
//
// A leaf is a node with no children.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [1, 100].
// - -100 <= Node.val <= 100
package binarytreepaths

import (
	"strconv"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func binaryTreePaths(root *TreeNode) []string {
	// Approach: Backtrack from the root, appending each child's value to the path and recording the path at every leaf.
	paths := []string{}

	var backtrack func(n *TreeNode, path []byte)

	backtrack = func(n *TreeNode, path []byte) {
		if n.Left == nil && n.Right == nil {
			// We found a leaf
			paths = append(paths, string(path))
			return
		}

		// Recursively explore left and right paths

		if n.Left != nil {
			backtrack(n.Left, strconv.AppendInt(append(path, '-', '>'), int64(n.Left.Val), 10))
		}

		if n.Right != nil {
			backtrack(n.Right, strconv.AppendInt(append(path, '-', '>'), int64(n.Right.Val), 10))
		}
	}

	backtrack(root, strconv.AppendInt(nil, int64(root.Val), 10))

	return paths
}
