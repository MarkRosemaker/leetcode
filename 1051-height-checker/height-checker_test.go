package heightchecker

import "testing"

func TestHeightChecker(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		heights []int
		want    int
	}{
		// heights:  [1,1,4,2,1,3]
		// expected: [1,1,1,2,3,4]
		// Indices 2, 4, and 5 do not match.
		{[]int{1, 1, 4, 2, 1, 3}, 3},
		// heights:  [5,1,2,3,4]
		// expected: [1,2,3,4,5]
		// All indices do not match.
		{[]int{5, 1, 2, 3, 4}, 5},
		// heights:  [1,2,3,4,5]
		// expected: [1,2,3,4,5]
		// All indices match.
		{[]int{1, 2, 3, 4, 5}, 0},

		{[]int{31, 81, 41, 78, 48, 2, 83, 48, 21, 20, 43, 15, 26, 78, 96, 55, 5, 46, 35, 89, 85, 54, 76, 64, 71, 36, 98, 94, 100, 7, 88, 92, 80, 43, 24, 89, 50, 61, 59, 20, 94, 57, 99, 62, 82, 46, 28, 57, 66, 62, 56, 15, 12, 63, 19, 35, 12, 26, 15, 59, 8, 44, 46, 45, 33, 20, 27, 31, 85, 15, 92, 63, 63, 40, 35, 95, 91, 1, 4, 57, 55, 68, 53, 28, 15, 94, 74, 89, 77, 7, 25, 63, 77, 24, 76, 44}, 95},
	} {
		if got := heightChecker(tc.heights); got != tc.want {
			t.Fatalf("heightChecker(%v) = %v, want %v", tc.heights, got, tc.want)
		}
	}
}
