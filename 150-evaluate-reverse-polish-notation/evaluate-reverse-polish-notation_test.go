package evaluatereversepolishnotation

import (
	"fmt"
	"testing"
)

func TestEvalRpn(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		tokens []string
		want   int
	}{
		// ((2 + 1) * 3) = 9
		{[]string{"2", "1", "+", "3", "*"}, 9},
		// (4 + (13 / 5)) = 6
		{[]string{"4", "13", "5", "/", "+"}, 6},
		// ((10 * (6 / ((9 + 3) * -11))) + 17) + 5
		// = ((10 * (6 / (12 * -11))) + 17) + 5
		// = ((10 * (6 / -132)) + 17) + 5
		// = ((10 * 0) + 17) + 5
		// = (0 + 17) + 5
		// = 17 + 5
		// = 22
		{[]string{"10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"}, 22},

		{[]string{"4", "3", "-"}, 1},
	} {
		fmt.Println("------")

		if got := evalRPN(tc.tokens); got != tc.want {
			t.Fatalf("evalRPN(%q) = %v, want %v", tc.tokens, got, tc.want)
		}
	}
}
