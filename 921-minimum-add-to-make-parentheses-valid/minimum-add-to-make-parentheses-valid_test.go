package minimumaddtomakeparenthesesvalid

import "testing"

func TestMinAddToMakeValid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want int
	}{
		{"())", 1},
		{"(((", 3},
		{"()", 0},
		{"()))((", 4},
	} {
		if got := minAddToMakeValid(tc.s); got != tc.want {
			t.Fatalf("minAddToMakeValid(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
