package findvalidpairofadjacentdigitsinstring

import (
	"testing"
)

func TestFindValidPair(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want string
	}{
		// Explanation:
		// Digit '2' appears 2 times and digit '3' appears 3 times. Each digit in the pair "23" appears in s exactly as many times as its numeric value. Hence, the output is "23".
		{"2523533", "23"},
		// Explanation:
		// Digit '2' appears 2 times and digit '1' appears 1 time. Hence, the output is "21".
		{"221", "21"},
		// Explanation:
		// There are no valid adjacent pairs.
		{"22", ""},
	} {
		if got := findValidPair(tc.s); got != tc.want {
			t.Fatalf("findValidPair(%q) = %q, want %q", tc.s, got, tc.want)
		}
	}
}
