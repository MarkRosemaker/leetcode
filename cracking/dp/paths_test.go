package dp

import "testing"

func TestCountPaths(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		grid [][]bool
		want int
	}{
		{[][]bool{{true}}, 1},
		{[][]bool{{true, true}, {true, true}}, 2},
		{[][]bool{{true, true, true}, {true, true, true}, {true, true, true}}, 6},
		{[][]bool{{true, false}, {true, true}}, 1},
		{[][]bool{{true, false}, {false, true}}, 0},
	} {
		paths := make([][]int, len(tc.grid))
		for i := range paths {
			paths[i] = make([]int, len(tc.grid[i]))
		}

		if got := countPaths(tc.grid, 0, 0, paths); got != tc.want {
			t.Errorf("countPaths(%v) = %d, want %d", tc.grid, got, tc.want)
		}
	}
}
