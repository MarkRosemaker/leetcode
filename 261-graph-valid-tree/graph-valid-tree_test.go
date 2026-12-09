package graphvalidtree

import (
	"fmt"
	"testing"
)

func TestValidTree(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n     int
		edges [][]int
		want  bool
	}{
		{5, [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 4}}, true},
		{5, [][]int{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {1, 4}}, false},
		{5, [][]int{{1, 2}, {1, 3}, {1, 4}, {2, 0}}, true}, // lowest number is not always root
		{5, nil, false},
		{6, [][]int{{0, 1}, {1, 2}, {3, 4}, {4, 5}, {5, 3}}, false}, // must be connected
		{5, [][]int{{0, 1}, {1, 2}, {2, 3}, {1, 3}}, false},
	} {
		fmt.Println("---", tc.edges, "---")

		if got := validTree(tc.n, tc.edges); got != tc.want {
			t.Fatalf("validTree(%v) = %v, want %v", tc.edges, got, tc.want)
		}
	}
}
