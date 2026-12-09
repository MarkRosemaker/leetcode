package subsets

import (
	"slices"
	"testing"
)

func TestSubsets(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want [][]int
	}{
		{[]int{1, 2, 3}, [][]int{{}, {1}, {2}, {1, 2}, {3}, {1, 3}, {2, 3}, {1, 2, 3}}},
		{[]int{0}, [][]int{{}, {0}}},
		{[]int{9, 0, 3, 5, 7}, [][]int{{}, {9}, {0}, {0, 9}, {3}, {3, 9}, {0, 3}, {0, 3, 9}, {5}, {5, 9}, {0, 5}, {0, 5, 9}, {3, 5}, {3, 5, 9}, {0, 3, 5}, {0, 3, 5, 9}, {7}, {7, 9}, {0, 7}, {0, 7, 9}, {3, 7}, {3, 7, 9}, {0, 3, 7}, {0, 3, 7, 9}, {5, 7}, {5, 7, 9}, {0, 5, 7}, {0, 5, 7, 9}, {3, 5, 7}, {3, 5, 7, 9}, {0, 3, 5, 7}, {0, 3, 5, 7, 9}}},
	} {
		for _, r := range tc.want {
			slices.Sort(r)
		}

		slices.SortFunc(tc.want, slices.Compare)

		got := subsets(tc.nums)
		for _, r := range got {
			slices.Sort(r)
		}

		slices.SortFunc(got, slices.Compare)

		if !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("subsets(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
