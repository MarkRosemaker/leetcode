package houserobber

import (
	"testing"
)

func TestRob(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		// Explanation: Rob house 1 (money = 1) and then rob house 3 (money = 3).
		// Total amount you can rob = 1 + 3 = 4.
		{[]int{1, 2, 3, 1}, 4},
		// Explanation: Rob house 1 (money = 2), rob house 3 (money = 9) and rob house 5 (money = 1).
		// Total amount you can rob = 2 + 9 + 1 = 12.
		{[]int{2, 7, 9, 3, 1}, 12},
		{[]int{1, 2, 1, 1}, 3},
		{[]int{4, 1, 2, 7, 5, 3, 1}, 14},
		{[]int{6, 6, 4, 8, 4, 3, 3, 10}, 27},
		{[]int{1, 2}, 2},
		{[]int{1, 7, 9, 4}, 11},
		{[]int{2, 1, 1, 2}, 4},
		{[]int{2, 2, 4, 3, 2, 5}, 11},
		{[]int{232, 161, 89, 177, 117, 212, 126, 247, 155, 197, 88, 217, 81, 207}, 1489},

		{[]int{2, 1, 1}, 3},
		{[]int{2}, 2},
		{[]int{2, 5, 2}, 5},
		{nil, 0}, // violates constraints but works
	} {
		if got := rob(tc.nums); got != tc.want {
			t.Fatalf("rob(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
