package maximumswap

import "testing"

func TestMaximumSwap(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		num  int
		want int
	}{
		// Swap the number 2 and the number 7.
		{2736, 7236},
		// No swap.
		{9973, 9973},

		{1993, 9913},
		{98368, 98863},

		{123, 321},
		{9123, 9321},
	} {
		if got := maximumSwap(tc.num); got != tc.want {
			t.Fatalf("maximumSwap(%v) = %v, want %v", tc.num, got, tc.want)
		}
	}
}
