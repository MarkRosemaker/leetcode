package loudandrich

import (
	"slices"
	"testing"
)

func TestLoudAndRich(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		richer [][]int
		quiet  []int
		want   []int
	}{
		// answer[0] = 5.
		// Person 5 has more money than 3, which has more money than 1, which has more money than 0.
		// The only person who is quieter (has lower quiet[x]) is person 7, but it is not clear if they have more money than person 0.
		// answer[7] = 7.
		// Among all people that definitely have equal to or more money than person 7 (which could be persons 3, 4, 5, 6, or 7), the person who is the quietest (has lower quiet[x]) is person 7.
		// The other answers can be filled out with similar reasoning.
		{[][]int{{1, 0}, {2, 1}, {3, 1}, {3, 7}, {4, 3}, {5, 3}, {6, 3}}, []int{3, 2, 5, 4, 6, 1, 7, 0}, []int{5, 5, 2, 5, 4, 5, 6, 7}},
		{[][]int{}, []int{0}, []int{0}},
	} {
		if got := loudAndRich(tc.richer, tc.quiet); !slices.Equal(got, tc.want) {
			t.Fatalf("loudAndRich(%v, %v) = %v, want %v", tc.richer, tc.quiet, got, tc.want)
		}

		if got := loudAndRich2(tc.richer, tc.quiet); !slices.Equal(got, tc.want) {
			t.Fatalf("loudAndRich2(%v, %v) = %v, want %v", tc.richer, tc.quiet, got, tc.want)
		}
	}
}
