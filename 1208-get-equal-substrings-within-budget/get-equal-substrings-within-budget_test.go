package getequalsubstringswithinbudget

import "testing"

func TestEqualSubstring(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s       string
		t       string
		maxCost int
		want    int
	}{
		// "abc" of s can change to "bcd". That costs 3, so the maximum length is 3.
		{"abcd", "bcdf", 3, 3},
		// Each character in s costs 2 to change to charactor in `t, so the maximum length is 1.`
		{"abcd", "cdef", 3, 1},
		// You can't make any change, so the maximum length is 1.
		{"abcd", "acde", 0, 1},

		{"krrgw", "zjxss", 19, 2},
	} {
		if got := equalSubstring(tc.s, tc.t, tc.maxCost); got != tc.want {
			t.Fatalf("equalSubstring(%q, %q, %v) = %v, want %v", tc.s, tc.t, tc.maxCost, got, tc.want)
		}
	}
}
