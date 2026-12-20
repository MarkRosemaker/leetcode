// Package distributecoinsinbinarytree is LeetCode problem 979, Distribute Coins in Binary Tree.
//
// Return the minimum number of moves to give every node of a binary tree exactly one coin.
//
// https://leetcode.com/problems/distribute-coins-in-binary-tree/
//
// You are given the root of a binary tree with n nodes where each node in the tree has node.val coins. There are n coins in total throughout the whole tree.
//
// In one move, we may choose two adjacent nodes and move one coin from one node to another. A move may be from parent to child, or from child to parent.
//
// Return the minimum number of moves required to make every node have exactly one coin.
//
// Constraints:
//
// - The number of nodes in the tree is n.
// - 1 <= n <= 100
// - 0 <= Node.val <= n
// - The sum of all Node.val is n.
package distributecoinsinbinarytree

import (
	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

func distributeCoins(root *TreeNode) int {
	// Approach: Recurse returning each subtree's coin surplus or deficit, adding its absolute value as the moves across that edge.
	numMoves := 0

	var dfs func(n *TreeNode) int

	dfs = func(n *TreeNode) int {
		if n == nil {
			return 0
		}

		// Calculate how many extra coin we are getting/need from the left
		coinsLeft := dfs(n.Left)

		// Transfer the coins to/from the left
		numMoves += abs(coinsLeft)

		// Calculate how many coins we are getting/need from the right
		coinsRight := dfs(n.Right)

		// Transfer the coins to/from the right
		numMoves += abs(coinsRight)

		return coinsLeft + coinsRight + n.Val - 1
	}

	// Note: should always return 0
	_ = dfs(root)

	return numMoves
}

func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}
