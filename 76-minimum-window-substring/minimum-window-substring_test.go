package minimumwindowsubstring

import (
	"testing"
)

func TestMinWindow(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		t    string
		want string
	}{
		// Explanation: The minimum window substring "BANC" includes 'A', 'B', and 'C' from string t.
		{"ADOBECODEBANC", "ABC", "BANC"},
		// Explanation: The entire string s is the minimum window.
		{"a", "a", "a"},
		// Explanation: Both 'a's from t must be included in the window.
		// Since the largest window of s only has one 'a', return empty string.
		{"a", "aa", ""},

		// some extra tests
		{"BANCADOBECODE", "ABC", "BANC"},
		{"ABCDEF", "ABC", "ABC"},
		{"GHABCDEF", "ABC", "ABC"},
		{"AABCABC", "ABC", "ABC"},
		{"AABCABCazAZ", "ABC", "ABC"},
	} {
		if got := minWindow(tc.s, tc.t); got != tc.want {
			t.Fatalf("minWindow(%q, %q) = %q, want %q", tc.s, tc.t, got, tc.want)
		}
	}
}
