package countandsay

import (
	"testing"
)

func TestCountAndSay(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		want string
	}{
		// This is the base case.
		// countAndSay(1) = "1"
		{1, "1"},
		// countAndSay(2) = say "1" = one 1 = "11"
		{2, "11"},
		// countAndSay(3) = say "11" = two 1's = "21"
		{3, "21"},
		// countAndSay(4) = say "21" = one 2 + one 1 = "12" + "11" = "1211"
		{4, "1211"},
	} {
		if got := countAndSay(tc.n); got != tc.want {
			t.Fatalf("countAndSay(%v) = %q, want %q", tc.n, got, tc.want)
		}
	}
}
