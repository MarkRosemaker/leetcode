package generateparentheses

import (
	"slices"
	"testing"
)

func TestGenerateParenthesis(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		want []string
	}{
		{3, []string{"((()))", "(()())", "(())()", "()(())", "()()()"}},
		{1, []string{"()"}},
		{4, []string{"(((())))", "((()()))", "((())())", "((()))()", "(()(()))", "(()()())", "(()())()", "(())(())", "(())()()", "()((()))", "()(()())", "()(())()", "()()(())", "()()()()"}},
	} {
		if got := generateParenthesis(tc.n); !slices.Equal(got, tc.want) {
			t.Fatalf("generateParenthesis(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}
