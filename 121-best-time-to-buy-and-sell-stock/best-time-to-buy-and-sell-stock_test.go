package besttimetobuyandsellstock

import (
	"testing"
)

func TestMaxProfit(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		prices []int
		expect int
	}{
		// Explanation: Buy on day 2 (price = 1) and sell on day 5 (price = 6), profit = 6-1 = 5.
		// Note that buying on day 2 and selling on day 1 is not allowed because you must buy before you sell.
		{[]int{7, 1, 5, 3, 6, 4}, 5},
		// Explanation: In this case, no transactions are done and the max profit = 0.
		{[]int{7, 6, 4, 3, 1}, 0},
	} {
		if got := maxProfit(tc.prices); got != tc.expect {
			t.Fatalf("maxProfit(%v) = %v, expect %v", tc.prices, got, tc.expect)
		}
	}
}
