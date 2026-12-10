// Package coinchange is LeetCode problem 322, Coin Change.
//
// Return the fewest number of coins needed to make up the given amount.
//
// https://leetcode.com/problems/coin-change/
//
// You are given an integer array coins representing coins of different denominations and an integer amount representing a total amount of money.
//
// Return the fewest number of coins that you need to make up that amount. If that amount of money cannot be made up by any combination of the coins, return -1.
//
// You may assume that you have an infinite number of each kind of coin.
//
// Constraints:
//
// - 1 <= coins.length <= 12
// - 1 <= coins[i] <= 2^31 - 1
// - 0 <= amount <= 10^4
package coinchange

func coinChange(coins []int, amount int) int {
	// Approach: Use dynamic programming to build up the solution from smaller subproblems.
	dp := make([]int, amount+1)
	for i := range dp {
		dp[i] = -1 // no solution (yet)
	}

	// initialize the result with the coins
	dp[0] = 0
	for _, coin := range coins {
		if coin < amount {
			dp[coin] = 1
		} else if coin == amount {
			return 1 // early exit
		} // else coin is too big
	}

	for am := 1; am <= amount; am++ {
		if dp[am] == 1 {
			continue // we already have the optimal solution for this amount
		}

		for _, coin := range coins {
			if diff := am - coin; diff < 0 || dp[diff] == -1 {
				continue // this coin is too big
			}

			// check the amount of coins for the difference
			if sol := dp[am-coin] + 1; sol < dp[am] || dp[am] == -1 {
				dp[am] = sol
			}
		}
	}

	return dp[amount]
}
