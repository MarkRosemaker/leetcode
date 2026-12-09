package ransomnote

import "testing"

func TestCanConstruct(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		ransomNote string
		magazine   string
		want       bool
	}{
		{"a", "b", false},
		{"aa", "ab", false},
		{"aa", "aab", true},
	} {
		if got := canConstruct(tc.ransomNote, tc.magazine); got != tc.want {
			t.Fatalf("canConstruct(%q, %q) = %v, want %v", tc.ransomNote, tc.magazine, got, tc.want)
		}
	}
}
