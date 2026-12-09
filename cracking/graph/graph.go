// Package graph holds a directed graph and two searches for a path through it.
package graph

// Graph is a directed graph whose nodes are looked up by id.
type Graph[T any] struct {
	nodeLookup map[int]*Node[T]
}

// NewGraph returns an empty graph.
func NewGraph[T any]() *Graph[T] {
	return &Graph[T]{
		nodeLookup: map[int]*Node[T]{},
	}
}

func (g *Graph[T]) getNode(id int) *Node[T] {
	return g.nodeLookup[id]
}

func (g *Graph[T]) addNode(id int) {
	g.nodeLookup[id] = &Node[T]{id: id}
}

func (g *Graph[T]) addEdge(source, destination int) {
	s := g.getNode(source)
	d := g.getNode(destination)
	s.adjacents.add(d)
}

// Nodes is a list of nodes.
type Nodes[T any] []*Node[T]

func (n *Nodes[T]) add(node *Node[T]) {
	*n = append(*n, node)
}

// Node is a node of a graph, with the nodes its edges lead to.
type Node[T any] struct {
	id        int
	adjacents Nodes[T]
}

func (g *Graph[T]) hasPathDFS(sorce, destination int) bool {
	s := g.getNode(sorce)
	d := g.getNode(destination)
	visited := map[*Node[T]]bool{}
	return hasPathDFS(s, d, visited)
}

func hasPathDFS[T any](s, d *Node[T], visited map[*Node[T]]bool) bool {
	if visited[s] {
		return false
	}

	visited[s] = true

	if s == d {
		return true
	}

	for _, child := range s.adjacents {
		if hasPathDFS(child, d, visited) {
			return true
		}
	}

	return false
}

func (g *Graph[T]) hasPathBFS(source, destination int) bool {
	return hasPathBFS(g.getNode(source), g.getNode(destination), map[*Node[T]]bool{})
}

func hasPathBFS[T any](s, d *Node[T], visited map[*Node[T]]bool) bool {
	nextToVisit := []*Node[T]{s}

	for len(nextToVisit) > 0 {
		node := nextToVisit[0]
		nextToVisit = nextToVisit[1:]

		if visited[node] {
			continue
		}

		if node == d {
			return true
		}

		visited[node] = true

		for _, child := range node.adjacents {
			nextToVisit = append(nextToVisit, child)
		}
	}

	return false
}
