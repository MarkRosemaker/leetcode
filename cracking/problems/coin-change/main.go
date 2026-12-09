// Package coinchange counts the ways to make change.
package coinchange

import "fmt"

// makeChange calculates the number of ways to make change for a given amount of money
// using a set of coins of different denominations.
func makeChange(coins []int, money int) int {
	return makeChangeHelper(coins, money, 0, make(map[string]int))
}

// makeChangeHelper counts the ways to make money from the coins from index on, remembering the counts in memo.
func makeChangeHelper(coins []int, money, index int, memo map[string]int) int {
	if money == 0 {
		return 1
	}

	if index >= len(coins) {
		return 0
	}

	key := fmt.Sprintf("%d-%d", money, index)
	if val, ok := memo[key]; ok {
		return val
	}

	amountWithCoin := 0
	ways := 0
	for amountWithCoin <= money {
		remaining := money - amountWithCoin
		ways += makeChangeHelper(coins, remaining, index+1, memo)
		amountWithCoin += coins[index]
	}

	memo[key] = ways

	return ways
}
