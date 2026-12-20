// Package validatebinarytreenodes is LeetCode problem 1361, Validate Binary Tree Nodes.
//
// Determine if numbered nodes with given left and right children form exactly one binary tree.
//
// https://leetcode.com/problems/validate-binary-tree-nodes/
//
// You have n binary tree nodes numbered from 0 to n - 1 where node i has two children leftChild[i] and rightChild[i], return true if and only if all the given nodes form exactly one valid binary tree.
//
// If node i has no left child then leftChild[i] will equal -1, similarly for the right child.
//
// Note that the nodes have no values and that we only use the node numbers in this problem.
//
// Constraints:
//
// - n == leftChild.length == rightChild.length
// - 1 <= n <= 10^4
// - -1 <= leftChild[i], rightChild[i] <= n - 1
package validatebinarytreenodes

func validateBinaryTreeNodes(n int, leftChild, rightChild []int) bool {
	// Approach: Count in-degrees to find exactly one root with no node having two parents, then BFS from it to check all n nodes are reached.
	// Count the in-degrees of each node
	// A valid tree must have exactly one root (in-degree 0)
	inDegrees := make([]int, n)
	childrenNodes := [][]int{leftChild, rightChild}
	for _, children := range childrenNodes {
		for _, child := range children {
			if child != -1 {
				inDegrees[child]++
			}
		}
	}

	// Find the root and check in-degrees
	root := -1
	for node, inDegree := range inDegrees {
		switch inDegree {
		case 0:
			if root != -1 {
				return false // two roots found
			}

			// This is the first node with in-degree 0, so it could be the root
			root = node
		case 1: // This is a valid child, nothing to do
		default:
			// More than one parent, so not a valid tree
			return false
		}
	}

	if root == -1 {
		return false // No root found, so not a valid tree
	}

	// Use BFS to count the number of nodes
	// A valid tree must have exactly n nodes
	queue := make([]int, 0, n)

	queue = append(queue, root)
	count := 0
	for len(queue) > 0 {
		// Pop the first node from the queue
		// and count it
		c := queue[0]
		queue = queue[1:]
		count++

		// Add the children to the queue
		for _, children := range childrenNodes {
			if children[c] != -1 {
				queue = append(queue, children[c])
			}
		}
	}

	return count == n
}
