package differentwaystoaddparentheses

import (
	"slices"
	"testing"
)

func TestDiffWaysToCompute(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		expression string
		want       []int
	}{
		// ((2-1)-1) = 0
		// (2-(1-1)) = 2
		{"2-1-1", []int{0, 2}},
		// (2*(3-(4*5))) = -34
		// ((2*3)-(4*5)) = -14
		// ((2*(3-4))*5) = -10
		// (2*((3-4)*5)) = -10
		// (((2*3)-4)*5) = 10
		{"2*3-4*5", []int{-34, -14, -10, -10, 10}},

		{"0+1", []int{1}},
	} {
		got := diffWaysToCompute(tc.expression)
		slices.Sort(got)

		if !slices.Equal(got, tc.want) {
			t.Fatalf("diffWaysToCompute(%q) = %v, want %v", tc.expression, got, tc.want)
		}
	}
}
