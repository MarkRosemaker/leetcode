package graph

import "testing"

func TestHasPath(t *testing.T) {
	t.Parallel()

	g := NewGraph[int]()
	for id := range 5 {
		g.addNode(id)
	}

	// 0 -> 1 -> 2 -> 0, and 3 -> 4.
	g.addEdge(0, 1)
	g.addEdge(1, 2)
	g.addEdge(2, 0)
	g.addEdge(3, 4)

	for _, tc := range []struct {
		from, to int
		want     bool
	}{
		{0, 2, true},
		{2, 1, true},
		{1, 1, true},
		{3, 4, true},
		{4, 3, false},
		{0, 4, false},
	} {
		if got := g.hasPathDFS(tc.from, tc.to); got != tc.want {
			t.Errorf("hasPathDFS(%d, %d) = %v, want %v", tc.from, tc.to, got, tc.want)
		}

		if got := g.hasPathBFS(tc.from, tc.to); got != tc.want {
			t.Errorf("hasPathBFS(%d, %d) = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}

	if id := g.getNode(3).id; id != 3 {
		t.Errorf("getNode(3).id = %d", id)
	}
}
