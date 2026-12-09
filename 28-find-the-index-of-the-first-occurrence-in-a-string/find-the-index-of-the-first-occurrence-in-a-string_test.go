package findtheindexofthefirstoccurrenceinastring

import (
	"testing"
)

func TestStrStr(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		haystack string
		needle   string
		want     int
	}{
		// Explanation: "sad" occurs at index 0 and 6.
		// The first occurrence is at index 0, so we return 0.
		{"sadbutsad", "sad", 0},
		// Explanation: "leeto" did not occur in "leetcode", so we return -1.
		{"leetcode", "leeto", -1},
		{"hell", "hello", -1},
	} {
		if got := strStr(tc.haystack, tc.needle); got != tc.want {
			t.Fatalf("strStr(%q, %q) = %v, want %v", tc.haystack, tc.needle, got, tc.want)
		}
	}
}
