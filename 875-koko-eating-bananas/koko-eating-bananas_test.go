package kokoeatingbananas

import "testing"

func TestMinEatingSpeed(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		piles []int
		h     int
		want  int
	}{
		{[]int{3, 6, 7, 11}, 8, 4},
		{[]int{30, 11, 23, 4, 20}, 5, 30},
		{[]int{30, 11, 23, 4, 20}, 6, 23},
		{[]int{312884470}, 312884469, 2},
		{[]int{332484035, 524908576, 855865114, 632922376, 222257295, 690155293, 112677673, 679580077, 337406589, 290818316, 877337160, 901728858, 679284947, 688210097, 692137887, 718203285, 629455728, 941802184}, 823855818, 14},
	} {
		if got := minEatingSpeed(tc.piles, tc.h); got != tc.want {
			t.Fatalf("minEatingSpeed(%v, %v) = %v, want %v", tc.piles, tc.h, got, tc.want)
		}
	}
}
