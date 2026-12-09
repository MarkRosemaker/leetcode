package longestsubstringwithoutrepeatingcharacters

import (
	"testing"
)

func TestLengthOfLongestSubstring(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want int
	}{
		// Explanation: The answer is "abc", with the length of 3.
		{"abcabcbb", 3},
		// Explanation: The answer is "b", with the length of 1.
		{"bbbbb", 1},
		// Explanation: The answer is "wke", with the length of 3.
		// Notice that the answer must be a substring, "pwke" is a subsequence and not a substring.
		{"pwwkew", 3},
		{"dvdf", 3},
		{" ", 1},
		{"abba", 2},
	} {
		if got := lengthOfLongestSubstring(tc.s); got != tc.want {
			t.Fatalf("lengthOfLongestSubstring(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
