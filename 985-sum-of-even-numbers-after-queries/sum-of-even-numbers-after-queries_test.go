package sumofevennumbersafterqueries

import (
	"slices"
	"testing"
)

func TestSumEvenAfterQueries(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums    []int
		queries [][]int
		want    []int
	}{
		// At the beginning, the array is [1,2,3,4].
		// After adding 1 to nums[0], the array is [2,2,3,4], and the sum of even values is 2 + 2 + 4 = 8.
		// After adding -3 to nums[1], the array is [2,-1,3,4], and the sum of even values is 2 + 4 = 6.
		// After adding -4 to nums[0], the array is [-2,-1,3,4], and the sum of even values is -2 + 4 = 2.
		// After adding 2 to nums[3], the array is [-2,-1,3,6], and the sum of even values is -2 + 6 = 4.
		{[]int{1, 2, 3, 4}, [][]int{{1, 0}, {-3, 1}, {-4, 0}, {2, 3}}, []int{8, 6, 2, 4}},
		{[]int{1}, [][]int{{4, 0}}, []int{0}},
	} {
		if got := sumEvenAfterQueries(slices.Clone(tc.nums), tc.queries); !slices.Equal(got, tc.want) {
			t.Fatalf("sumEvenAfterQueries(%v, %v) = %v, want %v", tc.nums, tc.queries, got, tc.want)
		}

		if got := sumEvenAfterQueries2(slices.Clone(tc.nums), tc.queries); !slices.Equal(got, tc.want) {
			t.Fatalf("sumEvenAfterQueries2(%v, %v) = %v, want %v", tc.nums, tc.queries, got, tc.want)
		}
	}
}
