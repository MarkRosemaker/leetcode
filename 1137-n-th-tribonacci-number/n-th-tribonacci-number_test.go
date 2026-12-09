package nthtribonaccinumber

import "testing"

func TestTribonacci(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		want int
	}{
		// T_3 = 0 + 1 + 1 = 2
		// T_4 = 1 + 1 + 2 = 4
		{4, 4},
		{25, 1389537},
	} {
		if got := tribonacci(tc.n); got != tc.want {
			t.Fatalf("tribonacci(%v) = %v, want %v", tc.n, got, tc.want)
		}
	}
}
