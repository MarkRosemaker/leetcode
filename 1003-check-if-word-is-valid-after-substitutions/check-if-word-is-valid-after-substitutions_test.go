package checkifwordisvalidaftersubstitutions

import "testing"

func TestIsValid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want bool
	}{
		// "" -> "abc" -> "aabcbc"
		// Thus, "aabcbc" is valid.
		{"aabcbc", true},
		// "" -> "abc" -> "abcabc" -> "abcabcabc" -> "abcabcababcc"
		// Thus, "abcabcababcc" is valid.
		{"abcabcababcc", true},
		// It is impossible to get "abccba" using the operation.
		{"abccba", false},
		// It is impossible to get "cababc" using the operation.
		{"cababc", false},

		{"babc", false},
		{"aabbcc", false},
		{"abacbc", false},
		{"aababcbccabc", false},
	} {
		if got := isValid(tc.s); got != tc.want {
			t.Fatalf("isValid(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
