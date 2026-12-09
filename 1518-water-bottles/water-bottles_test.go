package waterbottles

import "testing"

func TestNumWaterBottles(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		numBottles  int
		numExchange int
		want        int
	}{
		// You can exchange 3 empty bottles to get 1 full water bottle.
		// Number of water bottles you can drink: 9 + 3 + 1 = 13.
		{9, 3, 13},
		// You can exchange 4 empty bottles to get 1 full water bottle.
		// Number of water bottles you can drink: 15 + 3 + 1 = 19.
		{15, 4, 19},
		{5, 5, 6},
		{2, 3, 2},
	} {
		if got := numWaterBottles(tc.numBottles, tc.numExchange); got != tc.want {
			t.Fatalf("numWaterBottles(%v, %v) = %v, want %v", tc.numBottles, tc.numExchange, got, tc.want)
		}
	}
}
