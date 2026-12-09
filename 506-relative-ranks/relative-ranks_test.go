package relativeranks

import (
	"slices"
	"testing"
)

func TestFindRelativeRanks(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		score []int
		want  []string
	}{
		// The placements are [1^(st), 2^(nd), 3^(rd), 4^(th), 5^(th)].
		{[]int{5, 4, 3, 2, 1}, []string{"Gold Medal", "Silver Medal", "Bronze Medal", "4", "5"}},
		// The placements are [1^(st), 5^(th), 3^(rd), 2^(nd), 4^(th)].
		{[]int{10, 3, 8, 9, 4}, []string{"Gold Medal", "5", "Bronze Medal", "Silver Medal", "4"}},

		{[]int{10}, []string{"Gold Medal"}},
		{[]int{1, 2}, []string{"Silver Medal", "Gold Medal"}},
	} {
		if got := findRelativeRanks(tc.score); !slices.Equal(got, tc.want) {
			t.Fatalf("findRelativeRanks(%v) = %q, want %q", tc.score, got, tc.want)
		}
	}
}
