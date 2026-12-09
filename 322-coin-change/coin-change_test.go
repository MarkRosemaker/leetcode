package coinchange

import (
	"testing"
)

func TestCoinChange(t *testing.T) {
	t.Parallel()

	// t.Skip()
	for _, v := range []struct {
		coins    []int
		amount   int
		numCoins int
	}{
		{[]int{1, 2, 5}, 11, 3},
		{[]int{2}, 3, -1},
		{[]int{1}, 0, 0},
		{[]int{1, 2, 5}, 100, 20},
		{[]int{1}, 1, 1},
		{[]int{186, 419, 83, 408}, 6249, 20},
	} {
		if res := coinChange(v.coins, v.amount); res != v.numCoins {
			t.Fatalf("want: %d, got: %d", v.numCoins, res)
		}
	}
}
