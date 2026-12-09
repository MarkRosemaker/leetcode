package climbingstairs

import (
	"testing"
)

func TestClimbStairs(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		want int
	}{
		/*
			There are two ways to climb to the top.
			1. 1 step + 1 step
			2. 2 steps
		*/
		{2, 2},
		/*
			There are three ways to climb to the top.
			1. 1 step + 1 step + 1 step
			2. 1 step + 2 steps
			3. 2 steps + 1 step
		*/
		{3, 3},

		{45, 1836311903},
	} {
		if got := climbStairs(tc.n); got != tc.want {
			t.Fatalf("climbStairs(%v) = %v, want %v", tc.n, got, tc.want)
		}
	}
}
