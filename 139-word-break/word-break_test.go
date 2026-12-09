package wordbreak

import (
	"testing"
)

func TestWordBreak(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s        string
		wordDict []string
		want     bool
	}{
		// Explanation: Return true because "leetcode" can be segmented as "leet code".
		{"leetcode", []string{"leet", "code"}, true},
		// Explanation: Return true because "applepenapple" can be segmented as "apple pen apple".
		// Note that you are allowed to reuse a dictionary word.
		{"applepenapple", []string{"apple", "pen"}, true},
		{"catsandog", []string{"cats", "dog", "sand", "and", "cat"}, false},
		{"bb", []string{"a", "b", "bbb", "bbbb"}, true},
		{"aaaaaaa", []string{"aaaa", "aaa"}, true},
		{"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaab", []string{"a", "aa", "aaa", "aaaa", "aaaaa", "aaaaaa", "aaaaaaa", "aaaaaaaa", "aaaaaaaaa", "aaaaaaaaaa"}, false},
		{"aaaaaaaaaaaaaaaaaaaa", []string{"aaaaaaaaaaaaaaaaaaaa"}, true}, // max word length is 20
	} {
		if got := wordBreak(tc.s, tc.wordDict); got != tc.want {
			t.Fatalf("wordBreak(%q, %v) = %v, want %v", tc.s, tc.wordDict, got, tc.want)
		}
	}
}
