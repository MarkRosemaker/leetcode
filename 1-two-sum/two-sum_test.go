package twosum

import (
	"slices"
	"testing"
)

func TestTwoSum(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums   []int
		target int
		expect []int
	}{
		// Explanation: Because nums[0] + nums[1] == 9, we return [0, 1].
		{[]int{2, 7, 11, 15}, 9, []int{0, 1}},
		{[]int{3, 2, 4}, 6, []int{1, 2}},
		{[]int{3, 3}, 6, []int{0, 1}},
		{[]int{2, 7, 11, 15}, 9, []int{0, 1}},
		{[]int{3, 2, 4}, 6, []int{1, 2}},
		{[]int{3, 3}, 6, []int{0, 1}},
	} {
		if got := twoSum(tc.nums, tc.target); !slices.Equal(got, tc.expect) {
			t.Fatalf("twoSum(%v, %d) = %v, expect %v", tc.nums, tc.target, got, tc.expect)
		}
	}
}
