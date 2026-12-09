package validanagram

import "testing"

func TestIsAnagram(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		t    string
		want bool
	}{
		{"anagram", "nagaram", true},
		{"rat", "car", false},

		{"a", "ab", false},
		{"zoo", "ozo", true},
	} {
		if got := isAnagram(tc.s, tc.t); got != tc.want {
			t.Fatalf("isAnagram(%v, %v) = %v, want %v", tc.s, tc.t, got, tc.want)
		}
	}
}
