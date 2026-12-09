package longestvalidparentheses

import "testing"

func TestLongestValidParentheses(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want int
	}{
		// The longest valid parentheses substring is "()".
		{"(()", 2},
		// The longest valid parentheses substring is "()()".
		{")()())", 4},
		{"", 0},
		{"()(()", 2},
		{"()(())", 6},
	} {
		if got := longestValidParentheses(tc.s); got != tc.want {
			t.Fatalf("longestValidParentheses(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
