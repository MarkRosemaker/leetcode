package countsubmatriceswithallones

import "testing"

func TestNumSubmat(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		mat  [][]int
		want int
	}{
		// There are 6 rectangles of side 1x1.
		// There are 2 rectangles of side 1x2.
		// There are 3 rectangles of side 2x1.
		// There is 1 rectangle of side 2x2.
		// There is 1 rectangle of side 3x1.
		// Total number of rectangles = 6 + 2 + 3 + 1 + 1 = 13.
		{[][]int{{1, 0, 1}, {1, 1, 0}, {1, 1, 0}}, 13},
		// There are 8 rectangles of side 1x1.
		// There are 5 rectangles of side 1x2.
		// There are 2 rectangles of side 1x3.
		// There are 4 rectangles of side 2x1.
		// There are 2 rectangles of side 2x2.
		// There are 2 rectangles of side 3x1.
		// There is 1 rectangle of side 3x2.
		// Total number of rectangles = 8 + 5 + 2 + 4 + 2 + 2 + 1 = 24.
		{[][]int{{0, 1, 1, 0}, {0, 1, 1, 1}, {1, 1, 1, 0}}, 24},
		{[][]int{{1, 1, 1, 1, 1, 1}}, 21},
		{[][]int{{1, 0, 1}, {0, 1, 0}, {1, 0, 1}}, 5},
	} {
		if got := numSubmat(tc.mat); got != tc.want {
			t.Fatalf("numSubmat(%v) = %v, want %v", tc.mat, got, tc.want)
		}
	}
}
