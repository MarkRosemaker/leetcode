package validparentheses

import (
	"testing"
)

func TestIsValid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want bool
	}{
		{"()", true},
		{"()[]{}", true},
		{"(]", false},
		{"([])", true},
		{"(){}}{", false},
		{"[", false},
		{"[{", false},
		{"[[[[[[[[[[[[[[[[[[[", false},
		{"[[[[[[[[[[[[[[[[[[", false},
	} {
		if got := isValid(tc.s); got != tc.want {
			t.Fatalf("isValid(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
