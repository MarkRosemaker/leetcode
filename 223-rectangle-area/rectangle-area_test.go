package rectanglearea

import "testing"

func TestComputeArea(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		ax1, ay1, ax2, ay2 int
		bx1, by1, bx2, by2 int
		want               int
	}{
		{-3, 0, 3, 4, 0, -1, 9, 2, 45},
		{-2, -2, 2, 2, -2, -2, 2, 2, 16},
		{-2, -2, 2, 2, 3, 3, 4, 4, 17},
	} {
		if got := computeArea(tc.ax1, tc.ay1, tc.ax2, tc.ay2, tc.bx1, tc.by1, tc.bx2, tc.by2); got != tc.want {
			t.Fatalf("computeArea(%v, %v, %v, %v, %v, %v, %v, %v) = %v, want %v", tc.ax1, tc.ay1, tc.ax2, tc.ay2, tc.bx1, tc.by1, tc.bx2, tc.by2, got, tc.want)
		}
	}
}
