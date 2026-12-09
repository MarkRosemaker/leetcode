package ipo

import "testing"

func TestFindMaximizedCapital(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		k       int
		w       int
		profits []int
		capital []int
		want    int
	}{
		// Since your initial capital is 0, you can only start the project indexed 0.
		// After finishing it you will obtain profit 1 and your capital becomes 1.
		// With capital 1, you can either start the project indexed 1 or the project indexed 2.
		// Since you can choose at most 2 projects, you need to finish the project indexed 2 to get the maximum capital.
		// Therefore, output the final maximized capital, which is 0 + 1 + 3 = 4.
		{2, 0, []int{1, 2, 3}, []int{0, 1, 1}, 4},
		{3, 0, []int{1, 2, 3}, []int{0, 1, 2}, 6},

		{1, 0, []int{1, 2, 3}, []int{1, 1, 2}, 0},
		{10, 0, []int{1, 2, 3}, []int{0, 1, 2}, 6},
		{11, 11, []int{1, 2, 3}, []int{11, 12, 13}, 17},
	} {
		if got := findMaximizedCapital(tc.k, tc.w, tc.profits, tc.capital); got != tc.want {
			t.Fatalf("findMaximizedCapital(%v, %v, %v, %v) = %v, want %v", tc.k, tc.w, tc.profits, tc.capital, got, tc.want)
		}
	}
}
