package substringmatchingpattern

import (
	"fmt"
	"testing"
)

func TestHasMatch(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		p    string
		want bool
	}{
		// By replacing the '*' with "tcod", the substring "eetcode" matches the pattern.
		{"leetcode", "ee*e", true},
		// There is no substring matching the pattern.
		{"car", "c*v", false},
		// The substrings "u", "uc", and "uck" match the pattern.
		{"luck", "u*", true},
		{"luck", "foo*bar", false},
		{"foofooxyzbar", "foo*bar", true},
		{"foofooxyzbar", "*bar", true},
		{"ckckkk", "ck*kc", false},
		{"kvb", "k*v", true},
	} {
		fmt.Printf("tc.s: %v\n", tc.s)

		if got := hasMatch(tc.s, tc.p); got != tc.want {
			t.Fatalf("hasMatch(%v, %v) = %v, want %v", tc.s, tc.p, got, tc.want)
		}
	}
}
