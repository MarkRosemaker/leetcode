package countingbits

import (
	"slices"
	"testing"
)

func TestCountBits(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		want []int
	}{
		// 0 --> 0
		// 1 --> 1
		// 2 --> 10
		{2, []int{0, 1, 1}},
		// 0 --> 0
		// 1 --> 1
		// 2 --> 10
		// 3 --> 11
		// 4 --> 100
		// 5 --> 101
		{5, []int{0, 1, 1, 2, 1, 2}},
	} {
		if got := countBits(tc.n); !slices.Equal(got, tc.want) {
			t.Fatalf("countBits(%#b) = %v, want %v", tc.n, got, tc.want)
		}
	}
}
