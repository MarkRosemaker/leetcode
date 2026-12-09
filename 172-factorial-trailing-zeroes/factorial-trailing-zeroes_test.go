package factorialtrailingzeroes

import "testing"

func TestTrailingZeroes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		want int
	}{
		// 3! = 6, no trailing zero.
		{3, 0},
		// 5! = 120, one trailing zero.
		{5, 1},
		{0, 0},

		{30, 7},
	} {
		if got := trailingZeroes(tc.n); got != tc.want {
			t.Fatalf("trailingZeroes(%v) = %v, want %v", tc.n, got, tc.want)
		}
	}
}
