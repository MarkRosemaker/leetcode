package minimumdeletionstomakestringbalanced

import "testing"

func TestMinimumDeletions(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want int
	}{
		// You can either:
		// Delete the characters at 0-indexed positions 2 and 6 ("aababbab" -> "aaabbb"), or
		// Delete the characters at 0-indexed positions 3 and 6 ("aababbab" -> "aabbbb").
		{"aababbab", 2},
		// The only solution is to delete the first two characters.
		{"bbaaaaabb", 2},

		{"a", 0},
		{"b", 0},
	} {
		if got := minimumDeletions(tc.s); got != tc.want {
			t.Fatalf("minimumDeletions(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
