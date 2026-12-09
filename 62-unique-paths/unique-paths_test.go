package uniquepaths

import (
	"testing"
)

func TestUniquePaths(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		m    int
		n    int
		want int
	}{
		{3, 7, 28},
		/*
			From the top-left corner, there are a total of 3 ways to reach the bottom-right corner:
			1. Right -> Down -> Down
			2. Down -> Down -> Right
			3. Down -> Right -> Down
		*/
		{3, 2, 3},
		{7, 3, 28},
		{3, 3, 6},
		{1, 2, 1},
	} {
		if got := uniquePaths(tc.m, tc.n); got != tc.want {
			t.Fatalf("uniquePaths(%v, %v) = %v, want %v", tc.m, tc.n, got, tc.want)
		}
	}
}
