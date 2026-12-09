package addingtwonegabinarynumbers

import (
	"slices"
	"testing"
)

func TestAddNegabinary(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		arr1 []int
		arr2 []int
		want []int
	}{
		// arr1 represents 11, arr2 represents 5, the output represents 16.
		{[]int{1, 1, 1, 1, 1}, []int{1, 0, 1}, []int{1, 0, 0, 0, 0}},
		{[]int{0}, []int{0}, []int{0}},
		{[]int{0}, []int{1}, []int{1}},
		{[]int{1, 0}, []int{1}, []int{1, 1}},

		{[]int{1}, []int{1}, []int{1, 1, 0}},       // 1+1
		{[]int{1, 1, 0}, []int{1}, []int{1, 1, 1}}, // 2+1
		{[]int{1, 1, 1}, []int{1}, []int{1, 0, 0}}, // 3+1
	} {
		for _, arrs := range [][2][]int{
			{tc.arr1, tc.arr2},
			{tc.arr2, tc.arr1},
		} {
			if got := addNegabinary(slices.Clone(arrs[0]), slices.Clone(arrs[1])); !slices.Equal(got, tc.want) {
				t.Fatalf("addNegabinary(%v, %v) = %v => %d+%d=%d, want %v (%d)",
					arrs[0], arrs[1], got, toNum(arrs[0]), toNum(arrs[1]), toNum(got),
					tc.want, toNum(tc.want))
			}
		}
	}
}

func toNum(arr []int) int {
	res := 0
	for i, v := range arr {
		if v == 1 {
			res += toPower(len(arr) - i - 1)
		}
	}

	return res
}

func toPower(n int) int {
	if n == 0 {
		return 1
	}

	return -2 * toPower(n-1)
}
