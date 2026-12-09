package trappingrainwater

import (
	"testing"
)

func TestTrap(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		height []int
		want   int
	}{
		// Explanation: The above elevation map (black section) is represented by array [0,1,0,2,1,0,1,3,2,1,2,1]. In this case, 6 units of rain water (blue section) are being trapped.
		{[]int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}, 6},
		{[]int{4, 2, 0, 3, 2, 5}, 9},

		{[]int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}, 6},
	} {
		if got := trap(tc.height); got != tc.want {
			t.Fatalf("trap(%v) = %v, want %v", tc.height, got, tc.want)
		}
	}
}
