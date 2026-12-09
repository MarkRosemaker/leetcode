package allpathsfromsourcetotarget

import (
	"slices"
	"testing"
)

func TestAllPathsSourceTarget(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		graph [][]int
		want  [][]int
	}{
		// There are two paths: 0 -> 1 -> 3 and 0 -> 2 -> 3.
		{[][]int{{1, 2}, {3}, {3}, {}}, [][]int{{0, 1, 3}, {0, 2, 3}}},
		{[][]int{{4, 3, 1}, {3, 2, 4}, {3}, {4}, {}}, [][]int{{0, 4}, {0, 3, 4}, {0, 1, 3, 4}, {0, 1, 2, 3, 4}, {0, 1, 4}}},
		{[][]int{{1}, {}}, [][]int{{0, 1}}},
		{[][]int{{1, 2, 3}, {2}, {3}, {}}, [][]int{{0, 1, 2, 3}, {0, 2, 3}, {0, 3}}},
		{[][]int{{1, 3}, {2}, {3}, {}}, [][]int{{0, 1, 2, 3}, {0, 3}}},
		{[][]int{{3, 1}, {4, 6, 7, 2, 5}, {4, 6, 3}, {6, 4}, {7, 6, 5}, {6}, {7}, {}}, [][]int{{0, 3, 6, 7}, {0, 3, 4, 7}, {0, 3, 4, 6, 7}, {0, 3, 4, 5, 6, 7}, {0, 1, 4, 7}, {0, 1, 4, 6, 7}, {0, 1, 4, 5, 6, 7}, {0, 1, 6, 7}, {0, 1, 7}, {0, 1, 2, 4, 7}, {0, 1, 2, 4, 6, 7}, {0, 1, 2, 4, 5, 6, 7}, {0, 1, 2, 6, 7}, {0, 1, 2, 3, 6, 7}, {0, 1, 2, 3, 4, 7}, {0, 1, 2, 3, 4, 6, 7}, {0, 1, 2, 3, 4, 5, 6, 7}, {0, 1, 5, 6, 7}}},
	} {
		if got := allPathsSourceTarget(tc.graph); !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("allPathsSourceTarget(%v) = %v, want %v", tc.graph, got, tc.want)
		}
	}
}
