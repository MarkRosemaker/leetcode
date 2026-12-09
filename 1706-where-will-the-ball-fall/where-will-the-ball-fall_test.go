package wherewilltheballfall

import (
	"slices"
	"testing"
)

func TestFindBall(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		grid [][]int
		want []int
	}{
		// This example is shown in the photo.
		// Ball b0 is dropped at column 0 and falls out of the box at column 1.
		// Ball b1 is dropped at column 1 and will get stuck in the box between column 2 and 3 and row 1.
		// Ball b2 is dropped at column 2 and will get stuck on the box between column 2 and 3 and row 0.
		// Ball b3 is dropped at column 3 and will get stuck on the box between column 2 and 3 and row 0.
		// Ball b4 is dropped at column 4 and will get stuck on the box between column 2 and 3 and row 1.
		{[][]int{
			{1, 1, 1, -1, -1},
			{1, 1, 1, -1, -1},
			{-1, -1, -1, 1, 1},
			{1, 1, 1, 1, -1},
			{-1, -1, -1, -1, -1},
		}, []int{1, -1, -1, -1, -1}},
		// The ball gets stuck against the left wall.
		{[][]int{{-1}}, []int{-1}},
		{[][]int{{1, 1, 1, 1, 1, 1}, {-1, -1, -1, -1, -1, -1}, {1, 1, 1, 1, 1, 1}, {-1, -1, -1, -1, -1, -1}}, []int{0, 1, 2, 3, 4, -1}},
	} {
		if got := findBall(tc.grid); !slices.Equal(got, tc.want) {
			t.Fatalf("findBall(%v) = %v, want %v", tc.grid, got, tc.want)
		}
	}
}
