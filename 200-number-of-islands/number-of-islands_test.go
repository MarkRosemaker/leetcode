package numberofislands

import (
	"slices"
	"testing"
)

func TestNumIslands(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		grid [][]byte
		want int
	}{
		{[][]byte{
			[]byte("11110"),
			[]byte("11010"),
			[]byte("11000"),
			[]byte("00000"),
		}, 1},
		{[][]byte{
			[]byte("11000"),
			[]byte("11000"),
			[]byte("00100"),
			[]byte("00011"),
		}, 3},
		{[][]byte{
			[]byte("111"),
			[]byte("010"),
			[]byte("111"),
		}, 1},
	} {
		if got := numIslands(slices.Clone(tc.grid)); got != tc.want {
			t.Fatalf("numIslands(%q) = %v, want %v", tc.grid, got, tc.want)
		}
	}
}
