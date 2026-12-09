package reverseinteger

import "testing"

func TestReverse(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		x    int
		want int
	}{
		{123, 321},
		{-123, -321},
		{120, 21},
		{0, 0},
		{1534236469, 0},
	} {
		if got := reverse(tc.x); got != tc.want {
			t.Fatalf("reverse(%d) = %d, want %d", tc.x, got, tc.want)
		}
	}
}
