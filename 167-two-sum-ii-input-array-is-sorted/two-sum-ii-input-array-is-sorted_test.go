package twosumiiinputarrayissorted

import (
	"slices"
	"testing"
)

func TestTwoSum(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		numbers []int
		target  int
		want    []int
	}{
		// The sum of 2 and 7 is 9. Therefore index_1 = 1, index_2 = 2.
		{[]int{2, 7, 11, 15}, 9, []int{1, 2}},
		{[]int{2, 3, 4}, 6, []int{1, 3}},
		{[]int{-1, 0}, -1, []int{1, 2}},

		{[]int{5, 25, 75}, 100, []int{2, 3}},
	} {
		if got := twoSum(tc.numbers, tc.target); !slices.Equal(got, tc.want) {
			t.Fatalf("twoSum(%v, %v) = %v, want %v", tc.numbers, tc.target, got, tc.want)
		}
	}
}
