package besttimetobuyandsellstockii

import "testing"

func TestMaxProfit(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		prices []int
		want   int
	}{
		// Buy on day 2 (price = 1) and sell on day 3 (price = 5), profit = 5-1 = 4.
		// Then buy on day 4 (price = 3) and sell on day 5 (price = 6), profit = 6-3 = 3.
		// Total profit is 4 + 3 = 7.
		{[]int{7, 1, 5, 3, 6, 4}, 7},
		// Buy on day 1 (price = 1) and sell on day 5 (price = 5), profit = 5-1 = 4.
		// Total profit is 4.
		{[]int{1, 2, 3, 4, 5}, 4},
		// There is no way to make a positive profit, so we never buy the stock to achieve the maximum profit of 0.
		{[]int{7, 6, 4, 3, 1}, 0},
	} {
		if got := maxProfit(tc.prices); got != tc.want {
			t.Fatalf("maxProfit(%v) = %v, want %v", tc.prices, got, tc.want)
		}
	}
}
