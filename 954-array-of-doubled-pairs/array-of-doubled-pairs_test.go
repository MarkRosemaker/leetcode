package arrayofdoubledpairs

import "testing"

func TestCanReorderDoubled(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		arr  []int
		want bool
	}{
		{[]int{3, 1, 3, 6}, false},
		{[]int{2, 1, 2, 6}, false},
		// We can take two groups, [-2,-4] and [2,4] to form [-2,-4,2,4] or [2,4,-2,-4].
		{[]int{4, -2, 2, -4}, true},
		{[]int{1, 2, 4, 16, 8, 4}, false},
	} {
		if got := canReorderDoubled(tc.arr); got != tc.want {
			t.Fatalf("canReorderDoubled(%v) = %v, want %v", tc.arr, got, tc.want)
		}
	}
}
