package findtheleastfrequentdigit

import (
	"testing"
)

func TestFoo(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		want int
	}{
		// Explanation:
		// The least frequent digit in n is 1, which appears only once. All other digits appear twice.
		{n: 1553322, want: 1},
		// Explanation:
		// The least frequent digits in n are 7, 2, and 5; each appears only once.
		{n: 723344511, want: 2},
	} {
		if got := getLeastFrequentDigit(tc.n); got != tc.want {
			t.Fatalf("getLeastFrequentDigit(%v) = %v, want %v", tc.n, got, tc.want)
		}
	}
}
