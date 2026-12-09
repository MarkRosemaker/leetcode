package houserobberii

import "testing"

func TestRob(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		// You cannot rob house 1 (money = 2) and then rob house 3 (money = 2), because they are adjacent houses.
		{[]int{2, 3, 2}, 3},
		// Rob house 1 (money = 1) and then rob house 3 (money = 3).
		// Total amount you can rob = 1 + 3 = 4.
		{[]int{1, 2, 3, 1}, 4},
		{[]int{1, 2, 3}, 3},

		{[]int{1}, 1},
		{[]int{200, 3, 140, 20, 10}, 340},
		{[]int{7, 7, 7, 7, 7, 7, 7}, 21},
		{[]int{1, 2}, 2},
	} {
		if got := rob(tc.nums); got != tc.want {
			t.Fatalf("rob(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
