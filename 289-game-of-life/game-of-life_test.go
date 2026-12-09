package gameoflife

import (
	"slices"
	"testing"
)

func TestGameOfLife(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		board [][]int
		want  [][]int
	}{
		{[][]int{{0, 1, 0}, {0, 0, 1}, {1, 1, 1}, {0, 0, 0}}, [][]int{{0, 0, 0}, {1, 0, 1}, {0, 1, 1}, {0, 1, 0}}},
		{[][]int{{1, 1}, {1, 0}}, [][]int{{1, 1}, {1, 1}}},
	} {
		got := make([][]int, len(tc.board))
		for i, row := range tc.board {
			got[i] = slices.Clone(row)
		}

		if gameOfLife(got); !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("gameOfLife(%v) -> %v, want %v", tc.board, got, tc.want)
		}
	}
}
