// Package checkcompletenessofabinarytree is LeetCode problem 958, Check Completeness of a Binary Tree.
//
// Determine if a binary tree is complete.
//
// https://leetcode.com/problems/check-completeness-of-a-binary-tree/
//
// Given the root of a binary tree, determine if it is a complete binary tree.
//
// In a complete binary tree (http://en.wikipedia.org/wiki/Binary_tree#Types_of_binary_trees), every level, except possibly the last, is completely filled, and all nodes in the last level are as far left as possible. It can have between 1 and 2^h nodes inclusive at the last level h.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [1, 100].
// - 1 <= Node.val <= 1000
package checkcompletenessofabinarytree

import (
	"iter"
	"math"
	"slices"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func isCompleteTree(root *TreeNode) bool {
	// Approach: Walk the tree level by level, failing if a node follows the first missing child, and checking that the last level has no children.
	level := 1
	curLevel := []*TreeNode{root}
	for {
		nextLevel := make([]*TreeNode, int(math.Pow(2, float64(level))))

		reachedEnd := false
		i := 0
		for n := range children(curLevel) {
			switch {
			case n == nil:
				reachedEnd = true
			case reachedEnd:
				return false
			default:
				nextLevel[i] = n
				i++
			}
		}

		if reachedEnd {
			// Make sure that there is not yet another level
			return !slices.ContainsFunc(nextLevel[:i], func(n *TreeNode) bool {
				return n.Left != nil || n.Right != nil
			})
		}

		curLevel = nextLevel[:i]
		level++
	}
}

func children(nodes []*TreeNode) iter.Seq[*TreeNode] {
	return func(yield func(*TreeNode) bool) {
		for _, n := range nodes {
			if !yield(n.Left) || !yield(n.Right) {
				return
			}
		}
	}
}
