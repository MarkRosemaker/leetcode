package findallduplicatesinanarray

import (
	"fmt"
	"slices"
	"testing"
)

func TestFindDuplicates(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want []int
	}{
		{[]int{4, 3, 2, 7, 8, 2, 3, 1}, []int{2, 3}},
		{[]int{1, 1, 2}, []int{1}},
		{[]int{1}, []int{}},

		{[]int{39, 31, 8, 14, 14, 38, 5, 15, 29, 49, 18, 6, 30, 47, 8, 35, 2, 17, 6, 10, 29, 46, 41, 48, 1, 36, 5, 28, 46, 39, 7, 47, 18, 42, 17, 11, 36, 45, 21, 33, 24, 10, 24, 50, 25, 16, 9, 12, 11, 25}, []int{14, 8, 6, 29, 5, 46, 39, 47, 18, 17, 36, 10, 24, 11, 25}},
	} {
		slices.Sort(tc.want)

		fmt.Println("----------------")

		got := findDuplicates(slices.Clone(tc.nums))
		slices.Sort(got)

		if !slices.Equal(got, tc.want) {
			t.Fatalf("findDuplicates(%v) = %v, want %v", tc.nums, got, tc.want)
		}

		got = findDuplicates2(slices.Clone(tc.nums))
		slices.Sort(got)

		if !slices.Equal(got, tc.want) {
			t.Fatalf("findDuplicates2(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
