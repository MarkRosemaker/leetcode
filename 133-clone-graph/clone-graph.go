// Package clonegraph is LeetCode problem 133, Clone Graph.
//
// Return a deep copy (clone) of a connected undirected graph given a reference to a node.
//
// https://leetcode.com/problems/clone-graph/
//
// Given a reference of a node in a connected (https://en.wikipedia.org/wiki/Connectivity_(graph_theory)#Connected_graph) undirected graph.
//
// Return a deep copy (https://en.wikipedia.org/wiki/Object_copying#Deep_copy) (clone) of the graph.
//
// Each node in the graph contains a value (int) and a list (List[Node]) of its neighbors.
//
//	class Node {
//	    public int val;
//	    public List<Node> neighbors;
//	}
//
// Test case format:
//
// For simplicity, each node's value is the same as the node's index (1-indexed). For example, the first node with val == 1, the second node with val == 2, and so on. The graph is represented in the test case using an adjacency list.
//
// An adjacency list is a collection of unordered lists used to represent a finite graph. Each list describes the set of neighbors of a node in the graph.
//
// The given node will always be the first node with val = 1. You must return the copy of the given node as a reference to the cloned graph.
//
// Constraints:
//
// - The number of nodes in the graph is in the range [0, 100].
// - 1 <= Node.val <= 100
// - Node.val is unique for each node.
// - There are no repeated edges and no self-loops in the graph.
// - The Graph is connected and all nodes can be visited starting from the given node.
package clonegraph

// Node is a node of a graph, as LeetCode defines it.
type Node struct {
	Val       int
	Neighbors []*Node
}

const nodeListLen = 101

func cloneGraph(node *Node) *Node {
	// Approach: Use DFS to clone each node and its neighbors, keeping track of cloned nodes to avoid cycles.
	if node == nil {
		return nil
	}

	clones := make([]*Node, nodeListLen)

	var dp func(prev *Node) *Node

	dp = func(prev *Node) *Node {
		// check if the node was already cloned
		if clone := clones[prev.Val]; clone != nil {
			return clone
		}

		// create the clone for this node
		clone := &Node{
			Val:       prev.Val,
			Neighbors: make([]*Node, len(prev.Neighbors)),
		}
		clones[clone.Val] = clone

		// clone the neighbors
		for i, prevNeighbor := range prev.Neighbors {
			clone.Neighbors[i] = dp(prevNeighbor)
		}

		return clone
	}

	return dp(node)
}
