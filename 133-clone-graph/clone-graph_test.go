package clonegraph

import (
	"slices"
	"testing"
)

func TestCloneGraph(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		adjList [][]int
	}{
		// Explanation: There are 4 nodes in the graph.
		// 1st node (val = 1)'s neighbors are 2nd node (val = 2) and 4th node (val = 4).
		// 2nd node (val = 2)'s neighbors are 1st node (val = 1) and 3rd node (val = 3).
		// 3rd node (val = 3)'s neighbors are 2nd node (val = 2) and 4th node (val = 4).
		// 4th node (val = 4)'s neighbors are 1st node (val = 1) and 3rd node (val = 3).
		{[][]int{{2, 4}, {1, 3}, {2, 4}, {1, 3}}},
		// Explanation: Note that the input contains one empty list. The graph consists of only one node with val = 1 and it does not have any neighbors.
		{[][]int{{}}},
		// Explanation: This an empty graph, it does not have any nodes.
		{nil},
		{[][]int{{2, 3, 4}, {1, 7}, {1}, {1, 5, 6, 8}, {4}, {4}, {2}, {4}}},
	} {
		node := NewGraph(tc.adjList)
		cloned := cloneGraph(node)
		if node != nil && node == cloned {
			t.Fatal("copying not allowed")
		}

		got := cloned.NodeList().Adjacents()

		if !slices.EqualFunc(tc.adjList, got, slices.Equal) {
			t.Fatalf("cloneGraph(%v) = %v, want %v", tc.adjList, got, tc.adjList)
		}
	}
}

type NodeList []*Node

func NewGraph(adjList [][]int) *Node {
	if len(adjList) == 0 {
		return nil
	}

	nodes := make(NodeList, len(adjList)+1)
	for i, neighbors := range adjList {
		n := nodes.GetOrCreate(i + 1)
		for _, nb := range neighbors {
			n.Neighbors = append(n.Neighbors, nodes.GetOrCreate(nb))
		}
	}

	return nodes[1]
}

func (list NodeList) Adjacents() [][]int {
	adjList := make([][]int, 0, nodeListLen-1)

	for _, n := range list[1:] {
		if n == nil {
			break
		}

		adjList = append(adjList, n.Adjacents())
	}

	return adjList
}

func (n *Node) Adjacents() []int {
	neighbors := make([]int, len(n.Neighbors))
	for i, nb := range n.Neighbors {
		neighbors[i] = nb.Val
	}

	return neighbors
}

func (n *Node) NodeList() NodeList {
	list := make(NodeList, nodeListLen)
	if n == nil {
		return list
	}

	list.SetAll(n)

	return list
}

func (list *NodeList) GetOrCreate(val int) *Node {
	if n := (*list)[val]; n != nil {
		return n
	}

	n := &Node{Val: val}
	(*list)[val] = n

	return n
}

// SetAll sets this node and all its neighbors.
func (list *NodeList) SetAll(n *Node) {
	if (*list)[n.Val] != nil {
		return // already set
	}

	(*list)[n.Val] = n
	for _, nb := range n.Neighbors {
		list.SetAll(nb)
	}
}
