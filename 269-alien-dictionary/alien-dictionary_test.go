package aliendictionary

import (
	"testing"
)

func TestAlienOrder(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		words []string
		order string
	}{
		{[]string{"wrt", "wrf", "er", "ett", "rftt"}, "wertf"},
		{[]string{"z", "x"}, "zx"},
		// Explanation: The order is invalid, so return "".
		{[]string{"z", "x", "z"}, ""},
		{[]string{"z", "a"}, "za"},
		{[]string{"abc", "ab"}, "abc"},
		{[]string{"a", "b", "c", "d", "b"}, ""}, // cycle
	} {
		if got := alienOrder(tc.words); got != tc.order {
			t.Fatalf("alienOrder(%v) = %q, want %q", tc.words, got, tc.order)
		}
	}
}
