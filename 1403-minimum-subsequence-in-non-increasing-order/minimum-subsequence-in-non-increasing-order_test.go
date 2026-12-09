package minimumsubsequenceinnonincreasingorder

import (
	"slices"
	"testing"
)

func TestMinSubsequence(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want []int
	}{
		// The subsequences [10,9] and [10,8] are minimal such that the sum of their elements is strictly greater than the sum of elements not included, however, the subsequence [10,9] has the maximum total sum of its elements.
		{[]int{4, 3, 10, 9, 8}, []int{10, 9}},
		// The subsequence [7,7] has the sum of its elements equal to 14 which is not strictly greater than the sum of elements not included (14 = 4 + 4 + 6). Therefore, the subsequence [7,6,7] is the minimal satisfying the conditions. Note the subsequence has to returned in non-decreasing order.
		{[]int{4, 4, 7, 6, 7}, []int{7, 7, 6}},
		{[]int{6}, []int{6}},
		{[]int{}, []int{}}, // technically violates constraints
	} {
		if got := minSubsequence(tc.nums); !slices.Equal(got, tc.want) {
			t.Fatalf("minSubsequence(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
