package longestpalindromicsubstring

import (
	"testing"
)

func TestLongestPalindrome(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want string
	}{
		{"babad", "bab"},
		{"cbbd", "bb"},
		{"a", "a"},
	} {
		if got := longestPalindrome(tc.s); got != tc.want {
			t.Fatalf("longestPalindrome(%q) = %q, want %q", tc.s, got, tc.want)
		}

		if got := longestPalindrome2(tc.s); got != tc.want {
			t.Fatalf("longestPalindrome2(%q) = %q, want %q", tc.s, got, tc.want)
		}
	}
}
