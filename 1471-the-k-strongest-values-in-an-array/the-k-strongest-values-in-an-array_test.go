package thekstrongestvaluesinanarray

import (
	"slices"
	"testing"
)

func TestGetStrongest(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		arr  []int
		k    int
		want []int
	}{
		// Median is 3, the elements of the array sorted by the strongest are [5,1,4,2,3]. The strongest 2 elements are [5, 1]. [1, 5] is also accepted answer.
		// Please note that although |5 - 3| == |1 - 3| but 5 is stronger than 1 because 5 > 1.
		{[]int{1, 2, 3, 4, 5}, 2, []int{5, 1}},
		// Median is 3, the elements of the array sorted by the strongest are [5,5,1,1,3]. The strongest 2 elements are [5, 5].
		{[]int{1, 1, 3, 5, 5}, 2, []int{5, 5}},
		// Median is 7, the elements of the array sorted by the strongest are [11,8,6,6,7,7].
		// Any permutation of [11,8,6,6,7] is accepted.
		{[]int{6, 7, 11, 7, 6, 8}, 5, []int{11, 8, 6, 6, 7}},
		{[]int{6, -3, 7, 2, 11}, 3, []int{-3, 11, 2}},
		{[]int{-7, 22, 17, 3}, 2, []int{22, 17}},
	} {
		if got := getStrongest(tc.arr, tc.k); !slices.Equal(got, tc.want) {
			t.Fatalf("getStrongest(%v, %v) = %v, want %v", tc.arr, tc.k, got, tc.want)
		}
	}
}
