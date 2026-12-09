package dividetwointegers

import (
	"math"
	"testing"
)

func TestDivide(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		dividend int
		divisor  int
		want     int
	}{
		// 10/3 = truncate(3.33333..) = 3.
		{10, 3, 3},
		// 7/-3 = truncate(-2.33333..) = -2.
		{7, -3, -2},

		{-1, 1, -1},
		{math.MinInt32, -1, math.MaxInt32},
		{math.MinInt32, 1, math.MinInt32},
		{math.MinInt32, 4, math.MinInt32 / 4},
	} {
		if got := divide(tc.dividend, tc.divisor); got != tc.want {
			t.Fatalf("divide(%v, %v) = %v, want %v", tc.dividend, tc.divisor, got, tc.want)
		}
	}
}
