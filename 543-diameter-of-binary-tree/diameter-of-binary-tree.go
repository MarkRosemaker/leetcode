// Package diameterofbinarytree is LeetCode problem 543, Diameter of Binary Tree.
//
// Return the length of the longest path between any two nodes of a binary tree.
//
// https://leetcode.com/problems/diameter-of-binary-tree/
//
// Given the root of a binary tree, return the length of the diameter of the tree.
//
// The diameter of a binary tree is the length of the longest path between any two nodes in a tree. This path may or may not pass through the root.
//
// The length of a path between two nodes is represented by the number of edges between them.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [1, 10^4].
// - -100 <= Node.val <= 100
package diameterofbinarytree

import "github.com/MarkRosemaker/leetcode-ds/binarytree"

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func diameterOfBinaryTree(root *TreeNode) int {
	// Approach: Recurse returning each subtree's diameter and height, taking the best of the children's diameters and the path through the node.
	d, _ := getDiameterAndHeight(root)
	return d
}

func getDiameterAndHeight(n *TreeNode) (int, int) {
	// if this node is nil, the diameter is 0
	// and the height is considered -1, cancelling out a 1 we add for an edge that doesn't exist here
	if n == nil {
		return 0, -1
	}

	// calculate the diameter and the height of the left and right side
	dLeft, heightLeft := getDiameterAndHeight(n.Left)
	dRight, heightRight := getDiameterAndHeight(n.Right)

	// the diameter is the maximum of
	return max(
			// the diameter of the left and right side
			dLeft, dRight,
			// or the left and right height +2, representing a path through this node
			heightLeft+heightRight+2,
		),
		// the height is the maximum of the height of the right side and the right side plus 1
		max(heightLeft, heightRight) + 1
}
