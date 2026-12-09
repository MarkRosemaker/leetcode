package maximumvalueofkcoinsfrompiles

import (
	"testing"
)

func TestMaxValueOfCoins(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		piles [][]int
		k     int
		want  int
	}{
		{[][]int{{1, 100, 3}, {7, 8, 9}}, 2, 101},
		// The maximum total can be obtained if we choose all coins from the last pile.
		{[][]int{{100}, {100}, {100}, {100}, {100}, {100}, {1, 1, 1, 1, 1, 1, 700}}, 7, 706},
		{[][]int{
			{80, 62, 78, 78, 40, 59, 98, 35},
			{79, 19, 100, 15},
			{79, 2, 27, 73, 12, 13, 11, 37, 27, 55, 54, 55, 87, 10, 97, 26, 78, 20, 75, 23, 46, 94, 56, 32, 14, 70, 70, 37, 60, 46, 1, 53},
		}, 25, 1332},
		{[][]int{{37, 88}, {51, 64, 65, 20, 95, 30, 26}, {9, 62, 20}, {44}}, 9, 494},
		{[][]int{{94, 5, 6, 83, 77, 19, 67, 53, 52, 69, 23, 67, 10}, {37, 83, 46, 96, 9, 64, 24, 15}, {10, 45}, {1, 27, 2, 41}, {57, 7, 20, 91, 3, 4}, {26, 28, 74, 30, 42, 98}}, 12, 711},
	} {
		if got := maxValueOfCoins(tc.piles, tc.k); got != tc.want {
			t.Fatalf("maxValueOfCoins(%v, %v) = %v, want %v", tc.piles, tc.k, got, tc.want)
		}
	}
}
