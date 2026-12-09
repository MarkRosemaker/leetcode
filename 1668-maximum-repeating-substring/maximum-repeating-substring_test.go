package maximumrepeatingsubstring

import "testing"

func TestMaxRepeating(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		sequence string
		word     string
		want     int
	}{
		// "abab" is a substring in "ababc".
		{"ababc", "ab", 2},
		// "ba" is a substring in "ababc". "baba" is not a substring in "ababc".
		{"ababc", "ba", 1},
		// "ac" is not a substring in "ababc".
		{"ababc", "ac", 0},

		{"a", "a", 1},
		{"aaabaaaabaaabaaaabaaaabaaaabaaaaba", "aaaba", 5},
		{"baba", "b", 1},
	} {
		if got := maxRepeating(tc.sequence, tc.word); got != tc.want {
			t.Fatalf("maxRepeating(%q, %q) = %v, want %v", tc.sequence, tc.word, got, tc.want)
		}
	}
}
