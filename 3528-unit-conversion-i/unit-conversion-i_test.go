package unitconversioni

import (
	"slices"
	"testing"
)

func TestBaseUnitConversions(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		conversions [][]int
		want        []int
	}{
		// Explanation:
		// Convert a single unit of type 0 into 2 units of type 1 using conversions[0].
		// Convert a single unit of type 0 into 6 units of type 2 using conversions[0], then conversions[1].
		{[][]int{{0, 1, 2}, {1, 2, 3}}, []int{1, 2, 6}},
		// Convert a single unit of type 0 into 2 units of type 1 using conversions[0].
		// Convert a single unit of type 0 into 3 units of type 2 using conversions[1].
		// Convert a single unit of type 0 into 8 units of type 3 using conversions[0], then conversions[2].
		// Convert a single unit of type 0 into 10 units of type 4 using conversions[0], then conversions[3].
		// Convert a single unit of type 0 into 6 units of type 5 using conversions[1], then conversions[4].
		// Convert a single unit of type 0 into 30 units of type 6 using conversions[0], conversions[3], then conversions[5].
		// Convert a single unit of type 0 into 24 units of type 7 using conversions[1], conversions[4], then conversions[6].
		{[][]int{
			{0, 1, 2}, {0, 2, 3}, {1, 3, 4}, {1, 4, 5}, {2, 5, 2}, {4, 6, 3}, {5, 7, 4},
		}, []int{1, 2, 3, 8, 10, 6, 30, 24}},

		{[][]int{{1, 2, 3}, {0, 1, 2}}, []int{1, 2, 6}},
		{[][]int{{0, 2, 14}, {2, 1, 12}}, []int{1, 168, 14}},
		{[][]int{{0, 3, 4}, {3, 2, 7}, {2, 1, 12}}, []int{1, 336, 28, 4}},
	} {
		conversions := make([][]int, len(tc.conversions))
		for i, resp := range tc.conversions {
			conversions[i] = slices.Clone(resp)
		}

		if got := baseUnitConversions(conversions); !slices.Equal(got, tc.want) {
			t.Fatalf("baseUnitConversions(%v) = %v, want %v", tc.conversions, got, tc.want)
		}
	}
}
