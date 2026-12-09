package powxn

import (
	"math"
	"testing"
)

func TestMyPow(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		x    float64
		n    int
		want float64
	}{
		{2.0, 10, 1024.0},
		{2.1, 3, 9.261},
		// 2^(-2) = 1/2^2 = 1/4 = 0.25
		{2.0, -2, 0.25},

		{8.88023, 3, 700.28148},
		{0.44894, -5, 54.83508},
		{0.44528, 0, 1},
	} {
		if got := myPow(tc.x, tc.n); math.Abs(got-tc.want) > 1e-5 {
			t.Fatalf("myPow(%v, %v) = %v, want %v", tc.x, tc.n, got, tc.want)
		}
	}
}
